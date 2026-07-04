package repository

import (
	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) FindOrCreate(name, url, logo string) (*models.Company, error) {
	var company models.Company
	result := r.db.Where("name = ?", name).First(&company)
	if result.Error == gorm.ErrRecordNotFound {
		company = models.Company{Name: name, Url: url, Logo: logo}
		if err := r.db.Create(&company).Error; err != nil {
			return nil, err
		}
	}
	return &company, nil
}

func (r *CompanyRepository) FindAll() ([]models.Company, error) {
	var companies []models.Company
	err := r.db.Order("name asc").Find(&companies).Error
	return companies, err
}

func (r *CompanyRepository) ToggleBlocked(id uint) error {
	return r.db.Model(&models.Company{}).Where("id = ?", id).
		Update("blocked", gorm.Expr("NOT blocked")).Error
}

func (r *CompanyRepository) GetBlockedIDs() ([]uint, error) {
	var ids []uint
	err := r.db.Model(&models.Company{}).Where("blocked = ?", true).Pluck("id", &ids).Error
	return ids, err
}
