package models

import (
	"time"

	"gorm.io/gorm"
)

type Job struct {
	gorm.Model
	JobId            string       `json:"job_id" gorm:"uniqueIndex;size:255"`
	Position         string       `json:"position" gorm:"type:text"`
	CompanyID        uint         `json:"company_id" gorm:"index"`
	CompanyRef       Company      `json:"company_ref" gorm:"foreignKey:CompanyID"`
	Company          string       `json:"company" gorm:"type:text"`
	CompanyUrl       string       `json:"company_url" gorm:"type:text"`
	CompanyLogo      string       `json:"company_logo" gorm:"type:text"`
	Location         string       `json:"location" gorm:"type:text"`
	Date             string       `json:"date" gorm:"size:255"`
	Salary           string       `json:"salary" gorm:"size:255"`
	JobUrl           string       `json:"job_url" gorm:"type:text"`
	BenefitText      string       `json:"benefit_text" gorm:"type:text"`
	AgoTime          time.Time    `json:"ago_time"`
	AgoText          string       `json:"ago_text" gorm:"type:text"`
	IsDetailsFetched bool         `json:"is_details_fetched" gorm:"default:false"`
	ScraperID        uint         `json:"scrape_params_id" gorm:"index"`
	ScraperRef       ScrapeParams `json:"scraper_ref" gorm:"foreignKey:ScraperID"`
	IsViewed         bool         `json:"is_viewed"`
	IsApplied        bool         `json:"is_applied"`
	AppliedOn        *time.Time   `json:"applied_on"`
	IsJdAvailable    bool         `json:"is_jd_avaialable"`
	JdFetchedOn      *time.Time   `json:"jd_fetched_on"`
	Stats            *JobStats    `json:"stats" gorm:"foreignKey:JobID"`

	// job details fields
	JobDetail `gorm:"embedded"`
}

type JobDetail struct {
	RawHTML        string `json:"raw_html" gorm:"type:text"`
	Applicants     string `json:"applicants" gorm:"size:50"`
	SeniorityLevel string `json:"seniority_level" gorm:"size:100"`
	EmploymentType string `json:"employment_type" gorm:"size:100"`
	JobFunction    string `json:"job_function" gorm:"size:255"`
	Industries     string `json:"industries" gorm:"size:255"`
	IsClosed       bool   `json:"is_closed"`
	SalaryRange    string `json:"salary_range" gorm:"size:255"`
}

type JobStage string

const (
	JobStageNew       JobStage = "new"
	JobStageViewed    JobStage = "viewed"
	JobStageDraft     JobStage = "draft"
	JobStageSaved     JobStage = "saved"
	JobStageApplied   JobStage = "applied"
	JobStageHidden    JobStage = "hidden"
	JobStageSkipped   JobStage = "skipped"
	JobStageRejected  JobStage = "rejected"
	JobStageInterview JobStage = "interview"
	JobStageOffer     JobStage = "offer"
)

type JobStats struct {
	JobID     uint      `json:"job_id" gorm:"primaryKey"`
	Stage     JobStage  `json:"stage" gorm:"size:20;default:'new'"`
	UpdatedAt time.Time `json:"updated_at"`
}

type JobStageHistory struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	JobID     uint      `json:"job_id" gorm:"index"`
	Stage     JobStage  `json:"stage" gorm:"size:20;not null"`
	CreatedAt time.Time `json:"created_at"`
}

type JobNote struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	JobID     uint      `json:"job_id" gorm:"index"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
}
