package models

import "github.com/lib/pq"

type JobType string

const (
	JobTypeFullTime   JobType = "F"
	JobTypePartTime   JobType = "P"
	JobTypeContract   JobType = "C"
	JobTypeTemporary  JobType = "T"
	JobTypeInternship JobType = "I"
	JobTypeVolunteer  JobType = "V"
)

type RemoteFilter string

const (
	RemoteFilterOnSite RemoteFilter = "1"
	RemoteFilterRemote RemoteFilter = "2"
	RemoteFilterHybrid RemoteFilter = "3"
)

type ExperienceLevel string

const (
	ExperienceLevelInternship ExperienceLevel = "1"
	ExperienceLevelEntryLevel ExperienceLevel = "2"
	ExperienceLevelAssociate  ExperienceLevel = "3"
	ExperienceLevelMidSenior  ExperienceLevel = "4"
	ExperienceLevelDirector   ExperienceLevel = "5"
	ExperienceLevelExecutive  ExperienceLevel = "6"
)

type SortBy string

const (
	SortByRelevance SortBy = "R"
	SortByRecent    SortBy = "DD"
)

type DatePosted string

const (
	DatePostedPastMonth DatePosted = "r2592000"
	DatePostedPastWeek  DatePosted = "r604800"
	DatePosted24Hr      DatePosted = "r86400"
)

type BoolFilter string

const (
	BoolFilterTrue  BoolFilter = "true"
	BoolFilterFalse BoolFilter = "false"
)

type Salary string

const (
	Salary40K  Salary = "1"
	Salary60K  Salary = "2"
	Salary80K  Salary = "3"
	Salary100K Salary = "4"
	Salary120K Salary = "5"
)

type ScrapeParams struct {
	ID                  uint            `json:"id" gorm:"primaryKey"`
	Title               string          `json:"title" gorm:"size:255"`
	Keyword             string          `json:"keyword" gorm:"size:255"`
	Location            string          `json:"location" gorm:"size:255"`
	Salary              string          `json:"salary" gorm:"size:255"`
	DateSincePosted     DatePosted      `json:"date_since_posted" gorm:"size:20"`
	JobType             pq.StringArray  `json:"job_type" gorm:"type:text[]"`
	RemoteFilter        pq.StringArray  `json:"remote_filter" gorm:"type:text[]"`
	ExperienceLevel     pq.StringArray  `json:"experience_level" gorm:"type:text[]"`
	SortBy              SortBy          `json:"sort_by" gorm:"size:10"`
	Limit               uint            `json:"limit" gorm:"default:25"`
	Page                uint            `json:"page" gorm:"default:0"`
	GeoId               string           `json:"geo_id" gorm:"size:255"`
	HasVerification     BoolFilter `json:"has_verification" gorm:"size:5"`
	Under10Applications BoolFilter `json:"under_10_applications" gorm:"size:5"`
	Active              bool        `json:"active" gorm:"default:true"`
}
