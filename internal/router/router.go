package router

import (
	"net/http"

	"github.com/ali/linkedin-jobs/internal/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"
)

func New(db *gorm.DB) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	pageHandler := handlers.NewPageHandler(db)
	apiHandler := handlers.NewAPIHandler(db)

	// Static files
	fs := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))

	// Page routes
	r.Get("/", pageHandler.Home)
	r.Get("/jobs", pageHandler.Jobs)

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/jobs", apiHandler.ListJobs)
		r.Post("/jobs", apiHandler.CreateJob)
		r.Get("/jobs/{id}", apiHandler.GetJob)
		r.Put("/jobs/{id}", apiHandler.UpdateJob)
		r.Delete("/jobs/{id}", apiHandler.DeleteJob)
	})

	r.Route("/api/v1/internal", func(r chi.Router) {
		r.Get("/scrap", apiHandler.ScrapJobs)
	})

	return r
}
