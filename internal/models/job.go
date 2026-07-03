package models

import "gorm.io/gorm"

type Job struct {
	gorm.Model
	Title       string `json:"title" gorm:"size:255;not null"`
	Company     string `json:"company" gorm:"size:255;not null"`
	Location    string `json:"location" gorm:"size:255"`
	Description string `json:"description" gorm:"type:text"`
	URL         string `json:"url" gorm:"type:text"`
}
