package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
	"github.com/ali/linkedin-jobs/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/lib/pq"
)

type JobScraperHandler struct {
	jobRepo        *repository.JobRepository
	scrapRepo      *repository.ScrapeParamsRepository
	companyRepo    *repository.CompanyRepository
	crawler        *services.LinkedInScraper
	scrapStatsRepo *repository.ScrapeStatsRepository
}

func NewJobScraperHandler(
	jobRepo *repository.JobRepository,
	scrapRepo *repository.ScrapeParamsRepository,
	scrapStatsRepo *repository.ScrapeStatsRepository,
	companyRepo *repository.CompanyRepository,
	crawler *services.LinkedInScraper,
) *JobScraperHandler {
	return &JobScraperHandler{
		jobRepo:        jobRepo,
		scrapRepo:      scrapRepo,
		scrapStatsRepo: scrapStatsRepo,
		companyRepo:    companyRepo,
		crawler:        crawler,
	}
}

func (h *JobScraperHandler) StartScrap(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.scrapRepo.FindActive()
	if err != nil {
		log.Printf("[SCRAPER] ERROR: failed to retrieve scrape params: %v", err)
		repository.LogError("scraper", err, "failed to retrieve scrape params")
		http.Error(w, "Failed to retrieve jobs", http.StatusInternalServerError)
		return
	}

	go h.runScraper(jobs)

	log.Printf("[SCRAPER] Fetched %d jobs to start scraping", len(jobs))

	respondJSON(w, http.StatusOK, map[string]any{
		"message": fmt.Sprintf("Scraping initiated for %d active configurations",
			len(jobs)),
		"configs": len(jobs),
	})

}

func (h *JobScraperHandler) runScraper(jobs []models.ScrapeParams) {
	var wg sync.WaitGroup
	for _, crawlJob := range jobs {
		log.Printf("[SCRAPER] Processing config: id=%d title=%q keyword=%q", crawlJob.ID, crawlJob.Title, crawlJob.Keyword)
		pageNo := 0
		totalJobsFound := 0
		totalJobsSaved := 0
		scrapStats, err := h.scrapStatsRepo.Start(crawlJob.ID)
		if err != nil {
			log.Printf("[SCRAPER] ERROR: failed to start scrape stats for config id=%d: %v", crawlJob.ID, err)
		}
		for {
			if pageNo > 100 {
				log.Printf("[SCRAPER] stopped  page %d config id=%d", pageNo, crawlJob.ID)
				h.scrapStatsRepo.Complete(scrapStats, totalJobsFound, totalJobsSaved, pageNo-1)
				break
			}
			log.Printf("[SCRAPER] Fetching page %d for config id=%d", pageNo, crawlJob.ID)
			resp, err := h.crawler.GetLinkedinJobList(&crawlJob, int(pageNo), 0)
			if err != nil {
				log.Printf("[SCRAPER] ERROR: page %d config id=%d: %v", pageNo, crawlJob.ID, err)
				h.scrapStatsRepo.Fail(scrapStats, err.Error(), pageNo, totalJobsSaved, totalJobsFound)
				repository.LogError("scraper", err, fmt.Sprintf("config_id=%d page=%d", crawlJob.ID, pageNo))
				break
			}

			log.Printf("[SCRAPER] Got %d bytes page %d config id=%d, parsing in background", len(resp), pageNo, crawlJob.ID)

			wg.Add(1)
			go func(data []byte, configID uint, page int) {
				defer wg.Done()
				jobs, err := h.crawler.ParseJobList(data, configID)
				if err != nil {
					log.Printf("[SCRAPER] ERROR: parse failed config id=%d page=%d: %v", configID, page, err)
					repository.LogError("scraper", err, fmt.Sprintf("parse failed config_id=%d page=%d", configID, page))
					return
				}
				log.Printf("[SCRAPER] Parsed %d jobs from page %d config id=%d", len(jobs), page, configID)
				for i, _ := range jobs {
					company, err := h.companyRepo.FindOrCreate(jobs[i].Company, jobs[i].CompanyUrl, jobs[i].CompanyLogo)
					if err != nil {
						log.Printf("[SCRAPER] ERROR: company find/create failed err: %v, jobId: %s", err, jobs[i].JobId)
						repository.LogError("db", err, fmt.Sprintf("company save failed config_id=%d page=%d", configID, page))
					}
					jobs[i].CompanyID = company.ID
				}

				savedCount, err := h.jobRepo.CreateBatches(jobs)
				totalJobsFound += len(jobs)

				if err != nil {
					log.Printf("[SCRAPER] ERROR: save failed config id=%d page=%d: %v", configID, page, err)
					repository.LogError("db", err, fmt.Sprintf("save failed config_id=%d page=%d", configID, page))
				} else {
					log.Printf("[SCRAPER] Fetched %d jobs from page %d, Saved: %d, config id=%d", len(jobs), page, savedCount, configID)
					totalJobsSaved += int(savedCount)
					scrapStats.JobsSaved = totalJobsSaved
					scrapStats.JobsFound = totalJobsFound
					scrapStats.PagesScraped = pageNo - 1
					err := h.scrapStatsRepo.SaveProgress(scrapStats)
					if err != nil {
						log.Printf("[SCRAPER] ERROR: prgress  failed config id=%d page=%d: %v", configID, page, err)
						repository.LogError("db", err, fmt.Sprintf("save failed config_id=%d page=%d", configID, page))
					}
				}
			}(resp, crawlJob.ID, pageNo)

			pageNo++
			time.Sleep(time.Second)
		}
		log.Printf("[SCRAPER] Done fetching all pages for config id=%d", crawlJob.ID)
	}

	wg.Wait()
	log.Printf("[SCRAPER] All scraping complete")
}

func (h *JobScraperHandler) ScrapeConfig(w http.ResponseWriter, r *http.Request) {
	params, _ := h.scrapRepo.FindAll()
	success := r.URL.Query().Get("sccesss")

	// Get latest stats for each param
	statsMap := make(map[uint]models.ScrapeStats)
	for _, p := range params {
		stats, err := h.scrapStatsRepo.FindByParamsID(p.ID)
		if err == nil && len(stats) > 0 {
			statsMap[p.ID] = stats[0]
		}
	}

	// Get all recent runs
	allStats, _ := h.scrapStatsRepo.FindLatest(50)

	// Map param IDs to titles for display
	paramNames := make(map[uint]string)
	for _, p := range params {
		paramNames[p.ID] = p.Title
	}

	data := map[string]any{
		"ActivePage": "scrape-config",
		"Params":     params,
		"Stats":      statsMap,
		"AllStats":   allStats,
		"ParamNames": paramNames,
		"Success":    success,
	}
	renderAdminTemplate(w, "admin.html", data)
}

func (h *JobScraperHandler) CreateScrapeParams(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	param := models.ScrapeParams{
		Title:               r.FormValue("title"),
		Keyword:             r.FormValue("keyword"),
		Location:            r.FormValue("location"),
		GeoId:               r.FormValue("geo_id"),
		DateSincePosted:     models.DatePosted(r.FormValue("date_since_posted")),
		JobType:             pq.StringArray(r.Form["job_type"]),
		RemoteFilter:        pq.StringArray(r.Form["remote_filter"]),
		ExperienceLevel:     pq.StringArray(r.Form["experience_level"]),
		Salary:              r.FormValue("salary"),
		SortBy:              models.SortBy(r.FormValue("sort_by")),
		HasVerification:     models.BoolFilter(r.FormValue("has_verification")),
		Under10Applications: models.BoolFilter(r.FormValue("under_10_applications")),
		Active:              true,
	}

	h.scrapRepo.Create(&param)
	http.Redirect(w, r, "/admin/scrape-config?success=created", http.StatusSeeOther)
}

func (h *JobScraperHandler) ToggleScrapeParams(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	h.scrapRepo.ToggleActive(uint(id))
	http.Redirect(w, r, "/admin/scrape-config", http.StatusSeeOther)
}

func (h *JobScraperHandler) EditScrapeParams(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	param, err := h.scrapRepo.FindByID(uint(id))
	if err != nil {
		http.Error(w, "scraper not found", http.StatusNotFound)
		return
	}

	data := map[string]any{
		"ActivePage": "scrape-config",
		"Param":      param,
	}
	renderAdminTemplate(w, "admin_edit_scraper.html", data)
}

func (h *JobScraperHandler) UpdateScrapeParams(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	param, err := h.scrapRepo.FindByID(uint(id))
	if err != nil {
		http.Error(w, "scraper not found", http.StatusNotFound)
		return
	}

	r.ParseForm()
	param.Title = r.FormValue("title")
	param.Keyword = r.FormValue("keyword")
	param.Location = r.FormValue("location")
	param.GeoId = r.FormValue("geo_id")
	param.DateSincePosted = models.DatePosted(r.FormValue("date_since_posted"))
	param.JobType = r.Form["job_type"]
	param.RemoteFilter = r.Form["remote_filter"]
	param.ExperienceLevel = r.Form["experience_level"]
	param.Salary = r.FormValue("salary")
	param.SortBy = models.SortBy(r.FormValue("sort_by"))
	param.HasVerification = models.BoolFilter(r.FormValue("has_verification"))
	param.Under10Applications = models.BoolFilter(r.FormValue("under_10_applications"))

	h.scrapRepo.Update(param)
	http.Redirect(w, r, "/admin/scrape-config", http.StatusSeeOther)
}

/* JOB DETAILS SCRAPPRING */
func (h *JobScraperHandler) ScrapSingleJdHandler(w http.ResponseWriter, r *http.Request) {
	jobId := chi.URLParam(r, "jobId")
	if jobId == "" {
		http.Error(w, "job_id is required",
			http.StatusBadRequest)
		return
	}

	job, err := h.jobRepo.GetByJobId(jobId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot find job with id %s", jobId),
			http.StatusBadRequest)
		return
	}
	err = h.ScrapSingleJd(job.JobId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cannot fetch jd for job with id %s", jobId),
			http.StatusBadRequest)
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("Detail fetch successfull for job_id=%s", jobId),
	})

}

func (h *JobScraperHandler) StartJdScrapHandler(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.jobRepo.FindUnfetchedDetails()
	if err != nil {

	}
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func(jobId string) {
			defer wg.Done()
			h.ScrapSingleJd(job.JobId)
		}(job.JobId)
	}
	wg.Wait()
}

func (h *JobScraperHandler) ScrapSingleJd(jobId string) error {

	html, err := h.crawler.GetJobDetails(jobId, 0)
	if err != nil {
		return err
		// log and save error in db and continue
	}

	jd, err := h.crawler.ParseJobDetails(html)
	if err != nil {
		// log error and continue parsing with the next job
		return err
	}
	if err := h.jobRepo.SaveJobDetails(jobId, jd); err != nil {
		return err
	}
	return nil
}
