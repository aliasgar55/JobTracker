package repository

import (
	"runtime"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type AppErrorRepository struct {
	db *gorm.DB
}

var appErrorRepo *AppErrorRepository

func InitAppErrorRepo(db *gorm.DB) {
	appErrorRepo = NewAppErrorRepository(db)
}

func LogError(source string, err error, context string) {
	if appErrorRepo != nil {
		appErrorRepo.Log(source, err, context)
	}
}

func NewAppErrorRepository(db *gorm.DB) *AppErrorRepository {
	return &AppErrorRepository{db: db}
}

func (r *AppErrorRepository) Log(source string, err error, context string) {
	r.db.Create(&models.AppError{
		Source:  source,
		Message: err.Error(),
		Stack:   getStack(),
		Context: context,
	})
}

func getStack() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}
