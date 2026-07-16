package db

import (
	"ai-visibility-processor/internal/config"
	"ai-visibility-processor/internal/domain"
	"database/sql"
	"encoding/json"
	"time"
)

func LoadProjects(conn *sql.DB, cfg config.Config) ([]domain.Project, error) {
	query := `SELECT project_id, project_name, client_website_url, COALESCE(competitor_urls,'[]') FROM projects`

	var args []interface{}
	if !cfg.ProcessAllProjects && len(cfg.SpecificProjectIDs) > 0 {
		query += " WHERE project_id IN ("
		for i, id := range cfg.SpecificProjectIDs {
			if i > 0 {
				query += ","
			}
			query += "?"
			args = append(args, id)
		}
		query += ")"
	}

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []domain.Project
	for rows.Next() {
		var p domain.Project
		var compJSON string
		if err := rows.Scan(&p.ProjectID, &p.ProjectName, &p.ClientURL, &compJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(compJSON), &p.CompetitorURLs)
		if len(p.CompetitorURLs) > cfg.MaxCompetitors {
			p.CompetitorURLs = p.CompetitorURLs[:cfg.MaxCompetitors]
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

// VisRow is a single row from ai_visibility.
type VisRow struct {
	ID           int64
	Query        string
	Category     sql.NullString
	Intent       sql.NullString
	Source       string
	Links        []string
	Content      sql.NullString
	SearchVolume sql.NullInt64
	CreatedAt    time.Time
}

// LoadVisibilityRows fetches all today's rows for a project directly from
// ai_visibility. category, source, search_volume all come from this table.
func LoadVisibilityRows(conn *sql.DB, projectID string) ([]VisRow, error) {
	q := `
		SELECT id, query,
		       category,
			   intent,
			    COALESCE(source,''),
		       COALESCE(internal_links,'[]'),
		       content,
		       search_volume, created_at
		FROM ai_visibility
		WHERE project_id = ?
		  AND DATE(created_at) = CURDATE()`

	rows, err := conn.Query(q, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []VisRow
	for rows.Next() {
		var r VisRow
		var linksJSON string
		if err := rows.Scan(&r.ID, &r.Query, &r.Category, &r.Intent, &r.Source,
			&linksJSON, &r.Content, &r.SearchVolume, &r.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(linksJSON), &r.Links)
		out = append(out, r)
	}
	return out, rows.Err()
}
