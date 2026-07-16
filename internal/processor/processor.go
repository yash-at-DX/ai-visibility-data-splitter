package processor

import (
	"ai-visibility-processor/internal/config"
	"ai-visibility-processor/internal/db"
	"ai-visibility-processor/internal/domain"
	"database/sql"
	"fmt"
	"log"
)

type Processor struct {
	conn   *sql.DB
	cfg    config.Config
	logger *log.Logger
}

func New(conn *sql.DB, cfg config.Config, logger *log.Logger) *Processor {
	return &Processor{conn: conn, cfg: cfg, logger: logger}
}

func (p *Processor) Run() []domain.Summary {
	projects, err := db.LoadProjects(p.conn, p.cfg)
	if err != nil {
		p.logger.Fatalf("load projects: %v", err)
	}
	p.logger.Printf("✓ Loaded %d projects", len(projects))

	var summaries []domain.Summary
	for _, project := range projects {
		s := p.processOne(project)
		summaries = append(summaries, s)
	}
	return summaries
}

func (p *Processor) processOne(project domain.Project) domain.Summary {
	p.logger.Printf("→ %s (%s)", project.ProjectName, project.ProjectID)

	rows, err := p.buildRows(project)
	if err != nil {
		p.logger.Printf("✗ %s: %v", project.ProjectName, err)
		return domain.Summary{ProjectName: project.ProjectName, ProjectID: project.ProjectID,
			Status: fmt.Sprintf("Error: %v", err)}
	}

	if len(rows) == 0 && !p.cfg.IncludeEmptyResult {
		p.logger.Printf("⚠ no data for %s", project.ProjectName)
		return domain.Summary{ProjectName: project.ProjectName, ProjectID: project.ProjectID,
			Status: "No data"}
	}

	tableName := db.TableName(p.cfg.TablePrefix, project.ProjectID)
	fullTable := fmt.Sprintf("%s.%s", p.cfg.OutputSchema, tableName)

	if err := db.CreateTable(p.conn, p.cfg.OutputSchema, tableName, p.cfg.MaxCompetitors); err != nil {
		return domain.Summary{ProjectName: project.ProjectName, ProjectID: project.ProjectID,
			Status: fmt.Sprintf("Create table error: %v", err)}
	}

	if err := db.InsertRows(p.conn, p.cfg.OutputSchema, tableName, rows, p.cfg); err != nil {
		return domain.Summary{ProjectName: project.ProjectName, ProjectID: project.ProjectID,
			Status: fmt.Sprintf("Insert error: %v", err)}
	}

	p.logger.Printf("✓ %d rows → %s", len(rows), fullTable)
	return domain.Summary{
		ProjectName: project.ProjectName,
		ProjectID:   project.ProjectID,
		Rows:        len(rows),
		TableName:   fullTable,
		Status:      "Success",
	}
}

func (p *Processor) buildRows(project domain.Project) ([]domain.ResultRow, error) {
	clientDomain := extractDomain(project.ClientURL, p.cfg)

	compDomains := make([]string, len(project.CompetitorURLs))
	for i, u := range project.CompetitorURLs {
		compDomains[i] = extractDomain(u, p.cfg)
	}

	// Single query — fetch everything from ai_visibility directly
	visRows, err := db.LoadVisibilityRows(p.conn, project.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("load visibility: %w", err)
	}

	var results []domain.ResultRow

	for _, v := range visRows {
		clientURL, clientRank := findURLRank(v.Links, []string{clientDomain}, p.cfg)

		comps := make([]domain.CompetitorResult, p.cfg.MaxCompetitors)
		for i := 0; i < p.cfg.MaxCompetitors; i++ {
			if i < len(project.CompetitorURLs) {
				u, r := findURLRank(v.Links, []string{compDomains[i]}, p.cfg)
				comps[i] = domain.CompetitorResult{URL: u, Rank: r}
			}
		}

		results = append(results, domain.ResultRow{
			ID:           v.ID,
			PromptID:     v.ID,
			Prompt:       v.Query,
			ClientURL:    clientURL,
			ClientRank:   clientRank,
			SearchVolume: v.SearchVolume,
			Category:     v.Category,
			Intent:       v.Category,
			Source:       v.Source,
			Content:      v.Content,
			Competitors:  comps,
			CreatedAt:    v.CreatedAt,
		})
	}

	return results, nil
}
