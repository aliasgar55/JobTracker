package models

import (
	"time"

	"gorm.io/gorm"
)

type ScrapeStatus string

const (
	ScrapeStatusRunning ScrapeStatus = "running"
	ScrapeStatusSuccess ScrapeStatus = "success"
	ScrapeStatusFailed  ScrapeStatus = "failed"
)

type ScrapeStats struct {
	gorm.Model
	ScrapeParamsID uint         `json:"scrape_params_id"`
	Status         ScrapeStatus `json:"status" gorm:"size:20;not null"`
	JobsFound      int          `json:"jobs_found" gorm:"default:0"`
	JobsSaved      int          `json:"jobs_saved" gorm:"default:0"`
	PagesScraped   int          `json:"pages_scraped" gorm:"default:0"`
	ErrorMessage   string       `json:"error_message" gorm:"type:text"`
	StartedAt      time.Time    `json:"started_at"`
	CompletedAt    *time.Time   `json:"completed_at"`
}
