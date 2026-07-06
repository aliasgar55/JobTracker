package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
	"gorm.io/gorm"
)

var funcMap = template.FuncMap{
	"timeAgo": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		diff := time.Since(t)
		switch {
		case diff < time.Minute:
			return "just now"
		case diff < time.Hour:
			return fmt.Sprintf("%d minutes ago", int(diff.Minutes()))
		case diff < 24*time.Hour:
			return fmt.Sprintf("%d hours ago", int(diff.Hours()))
		case diff < 7*24*time.Hour:
			return fmt.Sprintf("%d days ago", int(diff.Hours()/24))
		case diff < 30*24*time.Hour:
			return fmt.Sprintf("%d weeks ago", int(diff.Hours()/(24*7)))
    default:
      return t.Format("Jan 02, 2006")
    }
  },
  "sub": func(a, b int) int { return a - b },
  "add": func(a, b int) int { return a + b },
  "seq": func(start, end int) []int {
    var s []int
    for i := start; i <= end; i++ {
      s = append(s, i)
    }
    return s
  },
  "contains": func(slice []string, val string) bool {
    for _, s := range slice {
      if s == val {
        return true
      }
    }
    return false
  },
}

type PageHandler struct {
	db        *gorm.DB
	scrapRepo *repository.ScrapeParamsRepository
}

func NewPageHandler(db *gorm.DB, scrapRepo *repository.ScrapeParamsRepository) *PageHandler {
	return &PageHandler{db: db, scrapRepo: scrapRepo}
}

func renderTemplate(w http.ResponseWriter, page string, data interface{}) {
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", page),
	))
	tmpl.ExecuteTemplate(w, "layout", data)
}

func renderAdminTemplate(w http.ResponseWriter, page string, data map[string]interface{}) {
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseFiles(
		filepath.Join("templates", "admin_layout.html"),
		filepath.Join("templates", page),
	))
	tmpl.ExecuteTemplate(w, "admin-layout", data)
}

func (h *PageHandler) Home(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home.html", nil)
}

func (h *PageHandler) Jobs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	sort := r.URL.Query().Get("sort")
	posted := r.URL.Query().Get("posted")
	location := r.URL.Query().Get("location")
	companyID := r.URL.Query().Get("company")
	pageStr := r.URL.Query().Get("page")
	perPageStr := r.URL.Query().Get("perPage")

	if sort == "" {
		sort = "recent"
	}

	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	perPage := 50
	if pp, err := strconv.Atoi(perPageStr); err == nil && (pp == 10 || pp == 20 || pp == 50 || pp == 100) {
		perPage = pp
	}
	offset := (page - 1) * perPage

	db := h.db.Model(&models.Job{})

	if query != "" {
		search := "%" + query + "%"
		db = db.Where("position ILIKE ? OR company ILIKE ?", search, search)
	}

	if location != "" {
		db = db.Where("location ILIKE ?", "%"+location+"%")
	}

	if companyID != "" {
		if cid, err := strconv.ParseUint(companyID, 10, 64); err == nil {
			db = db.Where("company_id = ?", cid)
		}
	}

	if posted != "" {
		var since time.Time
		now := time.Now()
		switch posted {
		case "24h":
			since = now.Add(-24 * time.Hour)
		case "week":
			since = now.Add(-7 * 24 * time.Hour)
		case "month":
			since = now.Add(-30 * 24 * time.Hour)
		}
		if !since.IsZero() {
			db = db.Where("ago_time >= ?", since)
		}
	}

	var total int64
	db.Count(&total)

	switch sort {
	case "oldest":
		db = db.Order("ago_time asc")
	case "added":
		db = db.Order("created_at desc")
	case "company":
		db = db.Order("company asc")
	case "location":
		db = db.Order("location asc")
	default:
		db = db.Order("ago_time desc")
	}

	var jobs []models.Job

	db.Select("id, job_id, position, company, company_url, company_logo, company_id, location, salary, benefit_text, job_url, ago_time, ago_text, scraper_id, is_viewed", "created_at").Preload("ScraperRef", func(db *gorm.DB) *gorm.DB {
		return db.Select("id, title")
	}).Offset(offset).Limit(perPage).Find(&jobs)

	totalPages := int(total) / perPage
	if int(total)%perPage != 0 {
		totalPages++
	}

  data := map[string]any{
    "Jobs":       jobs,
    "Query":      query,
    "Sort":       sort,
    "Posted":     posted,
    "Location":   location,
    "Company":    companyID,
    "Page":       page,
    "PerPage":    perPage,
    "TotalPages": totalPages,
    "Total":      total,
  }
	renderTemplate(w, "jobs.html", data)
}

func (h *PageHandler) Admin(w http.ResponseWriter, r *http.Request) {
	var totalJobs int64
	h.db.Model(&models.Job{}).Count(&totalJobs)

	activeScrapers, _ := h.scrapRepo.FindActive()

	var recentErrors int64
	h.db.Model(&models.AppError{}).Where("created_at > NOW() - INTERVAL '24 hours'").Count(&recentErrors)

	data := map[string]interface{}{
		"ActivePage":     "dashboard",
		"TotalJobs":      totalJobs,
		"ActiveScrapers": len(activeScrapers),
		"RecentErrors":   recentErrors,
	}
	renderAdminTemplate(w, "admin_dashboard.html", data)
}


