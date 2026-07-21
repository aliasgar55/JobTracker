package repository

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type JobRepository struct {
	db *gorm.DB
}

func NewJobRepository(db *gorm.DB) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) DB() *gorm.DB {
	return r.db
}

func (r *JobRepository) FindAll() ([]models.Job, error) {
	var jobs []models.Job
	err := r.db.Order("ago_time desc").Find(&jobs).Error
	return jobs, err
}

func (r *JobRepository) FindByID(id uint) (*models.Job, error) {
  var job models.Job
  err := r.db.Preload("Stats").Preload("ScraperRef").Preload("CompanyRef").First(&job, id).Error
  return &job, err
}

func (r *JobRepository) GetByJobId(jobId string) (*models.Job, error) {
	var job models.Job
	err := r.db.Where("job_id = ?", jobId).First(&job).Error
	return &job, err
}

func (r *JobRepository) Create(job *models.Job) error {
	return r.db.Create(job).Error
}

func (r *JobRepository) CreateBatches(jobs []models.Job) (int64, error) {
	result := r.db.Clauses(
		clause.OnConflict{DoNothing: true},
	).CreateInBatches(
		jobs, 100,
	)
	return result.RowsAffected, result.Error
}

func (r *JobRepository) Update(job *models.Job) error {
	return r.db.Save(job).Error
}

func (r *JobRepository) Delete(id uint) error {
	return r.db.Delete(&models.Job{}, id).Error
}

func (r *JobRepository) FindUnfetchedDetails() ([]models.Job, error) {
	var jobs []models.Job
	err := r.db.Select("id", "job_id").Where("is_details_fetched = ?", false).Order("created_at desc").Find(&jobs).Error
	return jobs, err
}

func (r *JobRepository) SaveJobDetails(jobId string, detail *models.JobDetail) error {
	return r.db.Model(&models.Job{}).Where("job_id = ?", jobId).Updates(map[string]any{
		"raw_html":           detail.RawHTML,
		"applicants":         detail.Applicants,
		"seniority_level":    detail.SeniorityLevel,
		"employment_type":    detail.EmploymentType,
		"job_function":       detail.JobFunction,
		"industries":         detail.Industries,
		"is_closed":          detail.IsClosed,
		"salary_range":       detail.SalaryRange,
		"is_details_fetched": true,
	}).Error
}

func (r *JobRepository) generateJobQueryByFilterAndQuery(f *models.JobListQueryParams) *gorm.DB {

	db := r.db.Debug().Model(&models.Job{}).
	        Joins("LEFT JOIN companies ON companies.id = jobs.company_id").
	        Where("companies.blocked = ?", false)

	if f.Query != "" {
		search := "%" + f.Query + "%"
		db = db.Where("position ILIKE ? OR company ILIKE ?", search, search)
	}

	if f.Location != "" {
		db = db.Where("location ILIKE ?", "%"+f.Location+"%")
	}

	if f.CompanyID != "" {
		if cid, err := strconv.ParseUint(f.CompanyID, 10, 64); err == nil {
			db = db.Where("company_id = ?", cid)
		}
	}

	if f.Posted != "" {
		var since time.Time
		now := time.Now()
		switch f.Posted {
		case "24h":
			since = now.Add(-24 * time.Hour)
		case "week":
			since = now.Add(-7 * 24 * time.Hour)
		case "month":
			since = now.Add(-30 * 24 * time.Hour)
		}
		if !since.IsZero() {
			db = db.Where("ago_time >= ?", since)
		}
	}
	sortOrder := r.getOrderClause(f.Sort)
	db = db.Order(sortOrder)

	return db
}

func (r *JobRepository) getOrderClause(sort string) string {
	switch sort {
	case "oldest":
		return "ago_time ASC, jobs.id ASC"
	case "added":
		return "jobs.created_at DESC, jobs.id DESC"
	case "company":
		return "company ASC, jobs.id ASC"
	case "location":
		return "location ASC, jobs.id ASC"
	default:
		return "ago_time DESC, jobs.id DESC"
	}
}

func (r *JobRepository) GetJobsList(filter *models.JobListQueryParams) (*[]models.Job, int64, error) {

	db := r.generateJobQueryByFilterAndQuery(filter)

	var total int64
	db.Count(&total)

	var jobs []models.Job

  db.Select(
		"jobs.id, job_id, position, company, company_url, company_logo, company_id, location, salary, benefit_text, job_url, ago_time, ago_text, scraper_id, is_viewed, is_details_fetched, jobs.created_at",
		).Preload(
		"ScraperRef", 
		func(db *gorm.DB) *gorm.DB {
			return db.Select("id, title")
  }).Preload("Stats").Offset(int(filter.Offset)).Limit(int(filter.Limit)).Find(&jobs)
	return &jobs, total, nil
}

func (r *JobRepository) GetAdjJobId(filter *models.JobListQueryParams, currentId uint) (uint, uint) {

	var result struct {
		PrevId uint `gorm:"column:prev_id"`
		NextId uint `gorm:"column:next_id"`
	}
	sortOrder := r.getOrderClause(filter.Sort)
	subQuery := r.generateJobQueryByFilterAndQuery(filter).Select(
		fmt.Sprintf(
			`jobs.id, 
		LAG(jobs.id) OVER(ORDER BY %s) as prev_id,
		LEAD(jobs.id) OVER(ORDER BY %s) as next_id
	  `, sortOrder, sortOrder))

	r.db.Debug().Table("(?) as sub", subQuery).Where("sub.id = ?", currentId).Scan(&result)
	return result.PrevId, result.NextId
}
