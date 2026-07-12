package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
	"github.com/go-chi/chi/v5"
)

type JobHandler struct {
	JobRepo   *repository.JobRepository
	StatsRepo *repository.JobStatsRepository
}

func NewJobHandler(
	jobRepo *repository.JobRepository,
	statsRepo *repository.JobStatsRepository,
) *JobHandler {
	return &JobHandler{
		JobRepo:   jobRepo,
		StatsRepo: statsRepo,
	}
}

func (h *PageHandler) Jobs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	posted := r.URL.Query().Get("posted")
	location := r.URL.Query().Get("location")
	companyID := r.URL.Query().Get("company")
	sort := r.URL.Query().Get("sort")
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
	if pp, err := strconv.Atoi(perPageStr); err == nil && (pp < 101) {
		perPage = pp
	}

	offset := (page - 1) * perPage

	queryStruct := &models.JobListQueryParams{
		Query:     query,
		Posted:    posted,
		Location:  location,
		CompanyID: companyID,
		Sort:      sort,
		Offset:    uint(offset),
		Limit:     uint(perPage),
	}
	// TODO: Fix the error not being used
	jobs, total, _ := h.jobRepo.GetJobsList(queryStruct)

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

func (h *JobHandler) GetAdjacentJobs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	sort := r.URL.Query().Get("sort")
	query := r.URL.Query().Get("q")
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
	if pp, err := strconv.Atoi(perPageStr); err == nil && (pp < 101) {
		perPage = pp
	}

	offset := (page - 1) * perPage

	queryStruct := &models.JobListQueryParams{
		Query:     query,
		Posted:    posted,
		Location:  location,
		CompanyID: companyID,
		Sort:      sort,
		Offset:    uint(offset),
	}

	prevId, nextId := h.JobRepo.GetAdjJobId(queryStruct, uint(id))

	respondJSON(w, http.StatusOK, map[string]uint{
		"prev_id": prevId,
		"next_id": nextId,
	})
}

func (h *JobScraperHandler) GetJobDetail(w http.ResponseWriter, r *http.Request) {
	jobId := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(jobId, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	job, err := h.jobRepo.FindByID(uint(id))
	if err != nil {
		http.Error(w, "job not found", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, job)
}

func (h *JobHandler) UpdateStage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var body struct {
		Stage string `json:"stage"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	log.Printf("[STATS] job_id=%d stage=%s", id, body.Stage)

	err = h.StatsRepo.UpdateStage(uint(id), models.JobStage(body.Stage))
	if err != nil {
		log.Printf("[STATS] ERROR: job_id=%d: %v", id, err)
		http.Error(w, "failed", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *JobHandler) GetJobStage(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
	}
	stage, err := h.StatsRepo.GetStats(uint(id))
	if err != nil {

		http.Error(w, "cannot find stage for the given job id", http.StatusBadRequest)
	}

	respondJSON(w, http.StatusOK, map[string]string{"stage": string(stage.Stage)})
}

func (h *JobHandler) Tracker(w http.ResponseWriter, r *http.Request) {
	stages := []models.JobStage{models.JobStageDraft, models.JobStageApplied, models.JobStageRejected}
	jobsByStage := h.StatsRepo.GetJobsByStages(stages)

	data := map[string]any{
		"DraftJobs":    jobsByStage[models.JobStageDraft],
		"AppliedJobs":  jobsByStage[models.JobStageApplied],
		"RejectedJobs": jobsByStage[models.JobStageRejected],
	}
	renderTemplate(w, "tracker.html", data)
}
