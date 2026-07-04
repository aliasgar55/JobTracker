package handlers
import (
	"net/http"

	"github.com/ali/linkedin-jobs/internal/models"
)

func (h *PageHandler) Errors(w http.ResponseWriter, r *http.Request) {
	var errors []models.AppError
	h.db.Order("created_at desc").Limit(100).Find(&errors)

	data := map[string]interface{}{
		"ActivePage": "errors",
		"Errors":     errors,
	}
	renderAdminTemplate(w, "admin_errors.html", data)
}
