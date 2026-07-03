package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/ali/linkedin-jobs/internal/models"
	"gorm.io/gorm"
)

type PageHandler struct {
	db        *gorm.DB
	templates *template.Template
}

func NewPageHandler(db *gorm.DB) *PageHandler {
	tmpl := template.Must(template.ParseGlob(filepath.Join("templates", "*.html")))
	return &PageHandler{db: db, templates: tmpl}
}

func (h *PageHandler) Home(w http.ResponseWriter, r *http.Request) {
	h.templates.ExecuteTemplate(w, "home.html", nil)
}

func (h *PageHandler) Jobs(w http.ResponseWriter, r *http.Request) {
	var jobs []models.Job
	if err := h.db.Order("created_at desc").Find(&jobs).Error; err != nil {
		http.Error(w, "failed to fetch jobs", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Jobs": jobs,
	}
	h.templates.ExecuteTemplate(w, "jobs.html", data)
}
