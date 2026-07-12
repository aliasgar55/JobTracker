package router

import (
	"net/http"

	"github.com/ali/linkedin-jobs/internal/handlers"
	customMiddleware "github.com/ali/linkedin-jobs/internal/middleware"
	"github.com/ali/linkedin-jobs/internal/repository"
	"github.com/ali/linkedin-jobs/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

func New(db *gorm.DB) http.Handler {
	r := chi.NewRouter()

	r.Use(customMiddleware.RequestLogger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	jobRepo := repository.NewJobRepository(db)
	scrapRepo := repository.NewScrapeParamsRepository(db)
	companyRepo := repository.NewCompanyRepository(db)
	scrapStatsRepo := repository.NewScrapeStatsRepository(db)
	statsRepo := repository.NewJobStatsRepository(db)
	crawler := services.NewScraper()

	pageHandler := handlers.NewPageHandler(db, scrapRepo, jobRepo)
	companyHandler := handlers.NewCompanyHandler(companyRepo)
	scraperHandler := handlers.NewJobScraperHandler(jobRepo, scrapRepo, scrapStatsRepo, companyRepo, crawler)
	jobHandler := handlers.NewJobHandler(jobRepo, statsRepo)

	// Static files
	fs := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))

	// Page routes
	r.Get("/", pageHandler.Home)
	r.Get("/jobs", pageHandler.Jobs)
	r.Get("/companies", companyHandler.Companies)
	r.Get("/tracker", jobHandler.Tracker)

	// Admin routes
	r.Get("/admin", pageHandler.Admin)
	r.Get("/admin/scrape-config", scraperHandler.ScrapeConfig)
	r.Get("/admin/errors", pageHandler.Errors)
	r.Get("/admin/companies", companyHandler.AdminCompanies)
	r.Post("/admin/companies/{id}", companyHandler.Action)
	r.Post("/admin/scrape-params", scraperHandler.CreateScrapeParams)
	r.Post("/admin/scrape-params/{id}/toggle", scraperHandler.ToggleScrapeParams)
	r.Get("/admin/scrape-config/{id}/edit", scraperHandler.EditScrapeParams)
	r.Post("/admin/scrape-params/{id}/edit", scraperHandler.UpdateScrapeParams)

	// API routes

	r.Route("/api/v1/internal", func(r chi.Router) {
		r.Post("/scrap", scraperHandler.StartScrap)
		r.Post("/scrap/jd", scraperHandler.StartJdScrapHandler)
		r.Post("/scrap/{jobId}/detail", scraperHandler.ScrapSingleJdHandler)
		r.Get("/jobs/{id}", scraperHandler.GetJobDetail)
		r.Get("/jobs/{id}/adjacent", jobHandler.GetAdjacentJobs)
		r.Post("/jobs/{id}/stage", jobHandler.UpdateStage)
		r.Get("/jobs/{id}/stage", jobHandler.GetJobStage)
	})

	return r
}
