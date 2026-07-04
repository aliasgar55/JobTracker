package models

import "gorm.io/gorm"

type Company struct {
	gorm.Model
	Name    string `json:"name" gorm:"uniqueIndex;size:255;not null"`
	Url     string `json:"url" gorm:"type:text"`
	Logo    string `json:"logo" gorm:"type:text"`
	Blocked bool   `json:"blocked" gorm:"default:false"`
	IsProductBased bool  `json:"is_product_based" gorm:"default:false"`
	IsServiceBased bool `json:"is_service_based" gorm:"default:false"`
	IsJobBoard    bool   `json:"is_job_board" gorm:"default:false"`
	Score  int    `json:"score" gorm:"default:0"`
}
