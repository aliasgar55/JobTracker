package models

import "gorm.io/gorm"

type AppError struct {
	gorm.Model
	Source  string `json:"source" gorm:"size:255;not null"`
	Message string `json:"message" gorm:"type:text;not null"`
	Stack   string `json:"stack" gorm:"type:text"`
	Context string `json:"context" gorm:"type:text"`
}
