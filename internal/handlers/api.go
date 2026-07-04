package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/ali/linkedin-jobs/internal/repository"
	"gorm.io/gorm"
)

type APIHandler struct {
	db      *gorm.DB
	errRepo *repository.AppErrorRepository
}

func NewAPIHandler(db *gorm.DB, errRepo *repository.AppErrorRepository) *APIHandler {
	return &APIHandler{db: db, errRepo: errRepo}
}


func (h *APIHandler) ScrapJobs(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "not implemented"})
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
