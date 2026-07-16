package db

import (
	"ai-visibility-processor/internal/config"
	"ai-visibility-processor/internal/domain"
	"database/sql"
	"fmt"
	"strings"
)

func CreateTable(conn *sql.DB, schema, table string, maxCompetitors int) error {
	compCols := ""
	for i := 1; i <= maxCompetitors; i++ {
		compCols += fmt.Sprintf(",\n  competitor_url%d TEXT NULL,\n  competitor_rank%d INT NULL", i, i)
	}

	ddl := fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s.%s (
  id            BIGINT NOT NULL AUTO_INCREMENT,
  prompt_id     BIGINT NOT NULL,
  prompt        TEXT NOT NULL,
  client_url    TEXT NULL,
  client_rank   INT NULL,
  search_volume INT NULL,
  category      VARCHAR(512) NULL,
  intent        VARCHAR(512) NULL,
  source        VARCHAR(255)%s,
  content       LONGTEXT NULL,
  date          DATE NOT NULL,
  created_at    DATETIME NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_prompt_date (prompt_id, date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`, schema, table, compCols)

	if _, err := conn.Exec(ddl); err != nil {
		return err
	}

	// Safe migration: add content to tables created before this column existed.
	_, _ = conn.Exec(fmt.Sprintf(
		"ALTER TABLE %s.%s ADD COLUMN content LONGTEXT NULL", schema, table))

	return nil
}

func InsertRows(conn *sql.DB, schema, table string, rows []domain.ResultRow, cfg config.Config) error {
	if len(rows) == 0 {
		return nil
	}

	// id is AUTO_INCREMENT — omit from INSERT, let DB assign it
	cols := "prompt_id, prompt, client_url, client_rank, search_volume, category, intent, source"
	ph := "?, ?, ?, ?, ?, ?, ?, ?"
	for i := 1; i <= cfg.MaxCompetitors; i++ {
		cols += fmt.Sprintf(", competitor_url%d, competitor_rank%d", i, i)
		ph += ", ?, ?"
	}
	cols += ", content, date, created_at"
	ph += ", ?, CURDATE(), NOW()"

	stmt, err := conn.Prepare(fmt.Sprintf(
		"INSERT IGNORE INTO %s.%s (%s) VALUES (%s)", schema, table, cols, ph))
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range rows {
		args := []interface{}{
			r.PromptID, r.Prompt,
			r.ClientURL, r.ClientRank,
			r.SearchVolume, r.Category, r.Intent, r.Source,
		}
		for _, c := range r.Competitors {
			args = append(args, c.URL, c.Rank)
		}
		args = append(args, r.Content)

		if _, err := stmt.Exec(args...); err != nil {
			return fmt.Errorf("insert prompt_id=%d: %w", r.PromptID, err)
		}
	}
	return nil
}

// TableName returns a safe table name from the project ID.
func TableName(prefix, projectID string) string {
	safe := strings.NewReplacer(
		" ", "_", "-", "_", ".", "_",
	).Replace(projectID)
	var b strings.Builder
	for _, r := range safe {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	return prefix + b.String()
}
