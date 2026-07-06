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

	// job details fields

	RawHTML        string `json:"raw_html" gorm:"type:text"`
	Applicants     string `json:"applicants" gorm:"size:50"`
	SeniorityLevel string `json:"seniority_level" gorm:"size:100"`
	EmploymentType string `json:"employment_type" gorm:"size:100"`
	JobFunction    string `json:"job_function" gorm:"size:255"`
	Industries     string `json:"industries" gorm:"size:255"`
	IsClosed       bool   `json:"is_closed"`
	SalaryRange    string `json:"salary_range" gorm:"size:255"`

}
