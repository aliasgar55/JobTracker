package models

import "gorm.io/gorm"

type Company struct {
	gorm.Model
	Name    string `json:"name" gorm:"uniqueIndex;size:255;not null"`
	Url     string `json:"url" gorm:"type:text"`
	Logo    string `json:"logo" gorm:"type:text"`
	Blocked bool   `json:"blocked" gorm:"default:false"`
}
