package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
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
  "safeHTML": func(s string) template.HTML {
    return template.HTML(s)
  },
  "duration": func(start time.Time, end *time.Time) string {
    if end == nil {
      return "-"
    }
    d := end.Sub(start)
    if d < time.Minute {
      return fmt.Sprintf("%ds", int(d.Seconds()))
    }
    return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
  },
  "join": func(arr []string, sep string) string {
    result := ""
    for i, s := range arr {
      if i > 0 { result += sep }
      result += s
    }
    return result
  },
}

type PageHandler struct {
	db        *gorm.DB
	scrapRepo *repository.ScrapeParamsRepository
	jobRepo *repository.JobRepository
}

func NewPageHandler(
	db *gorm.DB,
	scrapRepo *repository.ScrapeParamsRepository,
	jobRepo *repository.JobRepository,
) *PageHandler {
	return &PageHandler{
		db: db,
		scrapRepo: scrapRepo, 
		jobRepo: jobRepo,
	}
}


func renderTemplate(w http.ResponseWriter, page string, data any) {
  files := []string{
    filepath.Join("templates", "layout.html"),
    filepath.Join("templates", page),
  }
  partials, _ := filepath.Glob("templates/partials/*.html")
  files = append(files, partials...)

  tmpl := template.Must(template.New("").Funcs(funcMap).ParseFiles(files...))
  tmpl.ExecuteTemplate(w, "layout", data)
}

func renderAdminTemplate(w http.ResponseWriter, page string, data map[string]interface{}) {
  files := []string{
    filepath.Join("templates", "admin_layout.html"),
    filepath.Join("templates", page),
  }
  partials, _ := filepath.Glob("templates/partials/*.html")
  files = append(files, partials...)

  tmpl := template.Must(template.New("").Funcs(funcMap).ParseFiles(files...))
  tmpl.ExecuteTemplate(w, "admin-layout", data)
}

func (h *PageHandler) Home(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home.html", nil)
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


