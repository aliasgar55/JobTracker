package repository

import (
	"sort"
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) FindOrCreate(name, url, logo string) (*models.Company, error) {
	company := models.Company{Name: name, Url: url, Logo: logo}
	r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&company)

	if err := r.db.Unscoped().Where("name = ?", name).First(&company).Error; err != nil {
		return nil, err
	}
	if company.DeletedAt.Valid {
		r.db.Unscoped().Model(&company).Updates(map[string]any{
			"deleted_at": nil,
			"created_at": time.Now(),
			"logo": logo,
			"url": url,
		})
	}
	return &company, nil
}

func (r *CompanyRepository) FindAll() ([]models.Company, error) {
	var companies []models.Company
	err := r.db.Order("name asc").Find(&companies).Error
	return companies, err
}

func (r *CompanyRepository) Search(query string) ([]models.Company, error) {
	var companies []models.Company
	db := r.db.Order("name asc")
	if query != "" {
		db = db.Where("name ILIKE ?", "%"+query+"%")
	}
	err := db.Find(&companies).Error
	return companies, err
}

type CompanyWithStats struct {
	models.Company
	JobsLast24h int64
	TotalJobs   int64
}

func (r *CompanyRepository) SearchWithStats(query string, sortBy string) ([]CompanyWithStats, error) {
	var companies []models.Company
	db := r.db.Where("blocked = false").Order("name asc")
	if query != "" {
		db = db.Where("name ILIKE ?", "%"+query+"%")
	}
	db.Find(&companies)

	var results []CompanyWithStats
	for _, c := range companies {
		var totalJobs int64
		var jobsLast24h int64
		r.db.Model(&models.Job{}).Where("company_id = ?", c.ID).Count(&totalJobs)
		r.db.Model(&models.Job{}).Where("company_id = ? AND ago_time >= NOW() - INTERVAL '24 hours'", c.ID).Count(&jobsLast24h)
		results = append(results, CompanyWithStats{
			Company:     c,
			JobsLast24h: jobsLast24h,
			TotalJobs:   totalJobs,
		})
	}

	switch sortBy {
	case "jobs":
		sort.Slice(results, func(i, j int) bool {
			return results[i].TotalJobs > results[j].TotalJobs
		})
	case "recent":
		sort.Slice(results, func(i, j int) bool {
			return results[i].JobsLast24h > results[j].JobsLast24h
		})
	}

	return results, nil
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

func (r *CompanyRepository) UpdateType(id uint, companyType string) error {
	updates := map[string]interface{}{
		"is_product_based": false,
		"is_service_based": false,
		"is_job_board":     false,
	}
	switch companyType {
	case "product":
		updates["is_product_based"] = true
	case "service":
		updates["is_service_based"] = true
	case "jobboard":
		updates["is_job_board"] = true
	}
	return r.db.Model(&models.Company{}).Where("id = ?", id).Updates(updates).Error
}

func (r *CompanyRepository) Delete(id uint) error {
	return r.db.Delete(&models.Company{}, id).Error
}
