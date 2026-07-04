package repository

import (
	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type ScrapeParamsRepository struct {
	db *gorm.DB
}

func NewScrapeParamsRepository(db *gorm.DB) *ScrapeParamsRepository {
	return &ScrapeParamsRepository{db: db}
}

func (r *ScrapeParamsRepository) FindAll() ([]models.ScrapeParams, error) {
	var params []models.ScrapeParams
	err := r.db.Find(&params).Error
	return params, err
}

func (r *ScrapeParamsRepository) FindActive() ([]models.ScrapeParams, error) {
	var params []models.ScrapeParams
	err := r.db.Where("active = ?", true).Find(&params).Error
	return params, err
}

func (r *ScrapeParamsRepository) ToggleActive(id uint) error {
	return r.db.Model(&models.ScrapeParams{}).Where("id = ?", id).
		Update("active", gorm.Expr("NOT active")).Error
}

func (r *ScrapeParamsRepository) FindByID(id uint) (*models.ScrapeParams, error) {
	var params models.ScrapeParams
	err := r.db.First(&params, id).Error
	return &params, err
}

func (r *ScrapeParamsRepository) Create(params *models.ScrapeParams) error {
	return r.db.Create(params).Error
}

func (r *ScrapeParamsRepository) Update(params *models.ScrapeParams) error {
	return r.db.Save(params).Error
}

func (r *ScrapeParamsRepository) Delete(id uint) error {
	return r.db.Delete(&models.ScrapeParams{}, id).Error
}
