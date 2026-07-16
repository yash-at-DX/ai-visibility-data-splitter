package domain

import (
	"database/sql"
	"time"
)

type Project struct {
	ProjectID      string
	ProjectName    string
	ClientURL      string
	CompetitorURLs []string
}

type CompetitorResult struct {
	URL  *string
	Rank *int
}

type ResultRow struct {
	ID           int64
	PromptID     int64
	Prompt       string
	ClientURL    *string
	ClientRank   *int
	SearchVolume sql.NullInt64
	Category     sql.NullString
	Intent       sql.NullString
	Source       string
	Content      sql.NullString
	Competitors  []CompetitorResult
	Date         time.Time
	CreatedAt    time.Time
}

type Summary struct {
	ProjectName string
	ProjectID   string
	Rows        int
	TableName   string
	Status      string
}
