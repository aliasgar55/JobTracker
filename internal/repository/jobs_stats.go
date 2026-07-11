package repository

import (
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type JobStatsRepository struct {
	db *gorm.DB
}

func NewJobStatsRepository(db *gorm.DB) *JobStatsRepository {
	return &JobStatsRepository{db: db}
}

func (r *JobStatsRepository) GetStats(jobID uint) (*models.JobStats, error) {
	var stats models.JobStats
	r.db.Where("job_id = ?", jobID).FirstOrCreate(&stats,
		models.JobStats{JobID: jobID})
	return &stats, nil
}

func (r *JobStatsRepository) GetHistory(jobID uint) ([]models.JobStageHistory, error) {
	var history []models.JobStageHistory
	err := r.db.Where("job_id = ?", jobID).Order("created_at desc").Find(&history).Error
	return history, err
}

func (r *JobStatsRepository) GetNotes(jobID uint) ([]models.JobNote, error) {
	var notes []models.JobNote
	err := r.db.Where("job_id = ?", jobID).Order("created_at desc").Find(&notes).Error
	return notes, err
}

var stageRank = map[models.JobStage]int{
  models.JobStageNew:       0,
  models.JobStageViewed:    1,
  models.JobStageDraft:     2,
  models.JobStageSaved:     3,
  models.JobStageApplied:   4,
  models.JobStageInterview: 5,
  models.JobStageOffer:     6,
  models.JobStageRejected:  4,
  models.JobStageHidden:    1,
  models.JobStageSkipped:   1,
}

func (r *JobStatsRepository) UpdateStage(jobID uint, stage models.JobStage) error {
  now := time.Now()
  return r.db.Transaction(func(tx *gorm.DB) error {
    var existing models.JobStats
    tx.Where("job_id = ?", jobID).FirstOrCreate(&existing, models.JobStats{JobID: jobID, Stage: models.JobStageNew})

    // Don't downgrade
    if stageRank[stage] <= stageRank[existing.Stage] {
      return nil
    }

    if err := tx.Model(&models.JobStats{}).Where("job_id = ?", jobID).Updates(map[string]any{
      "stage":      stage,
      "updated_at": now,
    }).Error; err != nil {
      return err
    }
    return tx.Create(&models.JobStageHistory{
      JobID:     jobID,
      Stage:     stage,
      CreatedAt: now,
    }).Error
  })
}

func (r *JobStatsRepository) AddNote(jobID uint, content string) error {
	return r.db.Create(&models.JobNote{
		JobID:   jobID,
		Content: content,
	}).Error
}

func (r *JobStatsRepository) DeleteNote(noteID uint) error {
	return r.db.Delete(&models.JobNote{}, noteID).Error
}
