package repository

import (
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type ScrapeStatsRepository struct {
	db *gorm.DB
}

func NewScrapeStatsRepository(db *gorm.DB) *ScrapeStatsRepository {
	return &ScrapeStatsRepository{db: db}
}

func (r *ScrapeStatsRepository) Start(scrapeParamsID uint) (*models.ScrapeStats, error) {
	stats := models.ScrapeStats{
		ScrapeParamsID: scrapeParamsID,
		Status:         models.ScrapeStatusRunning,
		StartedAt:      time.Now(),
	}
	err := r.db.Create(&stats).Error
	return &stats, err
}

func (r *ScrapeStatsRepository) Complete(stats *models.ScrapeStats, jobsFound, jobsSaved, pages int) error {
	now := time.Now()
	stats.Status = models.ScrapeStatusSuccess
	stats.JobsFound = jobsFound
	stats.JobsSaved = jobsSaved
	stats.PagesScraped = pages
	stats.CompletedAt = &now
	return r.db.Save(stats).Error
}

func (r *ScrapeStatsRepository) Fail(stats *models.ScrapeStats, errMsg string, pages, jobsSaved, jobsFound int) error {
	now := time.Now()
	stats.Status = models.ScrapeStatusFailed
	stats.ErrorMessage = errMsg
	stats.PagesScraped = pages
	stats.CompletedAt = &now
	stats.JobsSaved = jobsSaved
	stats.JobsFound = jobsFound
	return r.db.Save(stats).Error
}

func (r *ScrapeStatsRepository) SaveProgress(stats *models.ScrapeStats) error {
	return r.db.Save(stats).Error
}

func (r *ScrapeStatsRepository) FindByParamsID(scrapeParamsID uint) ([]models.ScrapeStats, error) {
	var stats []models.ScrapeStats
	err := r.db.Where("scrape_params_id = ?", scrapeParamsID).Order("created_at desc").Limit(10).Find(&stats).Error
	return stats, err
}

func (r *ScrapeStatsRepository) FindLatest(limit int) ([]models.ScrapeStats, error) {
	var stats []models.ScrapeStats
	err := r.db.Order("created_at desc").Limit(limit).Find(&stats).Error
	return stats, err
}
