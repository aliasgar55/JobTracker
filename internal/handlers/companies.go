package handlers

import (
	"net/http"
	"strconv"

	"github.com/ali/linkedin-jobs/internal/repository"
	"github.com/go-chi/chi/v5"
)

type CompanyHandler struct {
	companyRepo *repository.CompanyRepository
}

func NewCompanyHandler(companyRepo *repository.CompanyRepository) *CompanyHandler {
	return &CompanyHandler{companyRepo: companyRepo}
}

func (h *CompanyHandler) Companies(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "recent"
	}
	companies, _ := h.companyRepo.SearchWithStats(query, sort)
	data := map[string]interface{}{
		"Companies": companies,
		"Query":     query,
		"Sort":      sort,
	}
	renderTemplate(w, "companies.html", data)
}

func (h *CompanyHandler) AdminCompanies(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	companies, _ := h.companyRepo.Search(query)
	data := map[string]interface{}{
		"ActivePage": "companies",
		"Companies":  companies,
		"Query":      query,
	}
	renderAdminTemplate(w, "admin_companies.html", data)
}

func (h *CompanyHandler) Action(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	action := r.FormValue("action")

	switch action {
	case "toggle":
		h.companyRepo.ToggleBlocked(uint(id))
	case "type":
		h.companyRepo.UpdateType(uint(id), r.FormValue("type"))
	case "delete":
		h.companyRepo.Delete(uint(id))
	}

	http.Redirect(w, r, "/admin/companies", http.StatusSeeOther)
}
