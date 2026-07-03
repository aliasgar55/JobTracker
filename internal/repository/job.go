package repository

import (
	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type JobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) FindAll() ([]models.Job, error) {
	var jobs []models.Job
	err := r.db.Order("created_at desc").Find(&jobs).Error
	return jobs, err
}

func (r *JobRepository) FindByID(id uint) (*models.Job, error) {
	var job models.Job
	err := r.db.First(&job, id).Error
	return &job, err
}

func (r *JobRepository) Create(job *models.Job) error {
	return r.db.Create(job).Error
}

func (r *JobRepository) Update(job *models.Job) error {
	return r.db.Save(job).Error
}

func (r *JobRepository) Delete(id uint) error {
	return r.db.Delete(&models.Job{}, id).Error
}
