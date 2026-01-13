package student

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"

	"go-service/internal/pdf"
)

type Handler struct {
	Client *Client
}

func NewHandler(client *Client) *Handler {
	return &Handler{
		Client: client,
	}
}

// RegisterRoutes registers student routes on the provided router
func (h *Handler) RegisterRoutes(router *httprouter.Router) {
	router.GET("/api/v1/students/:id/report", h.GetStudentReport)
}

// GetStudentReport handles GET /api/v1/students/:id/report
func (h *Handler) GetStudentReport(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	studentID := ps.ByName("id")

	if studentID == "" {
		writeJSONError(w, http.StatusBadRequest, "Student ID is required")
		return
	}

	student, err := h.Client.GetByID(studentID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to fetch student data", err.Error())
		return
	}

	pdfBytes, err := pdf.GenerateStudentReport(student)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Failed to generate PDF report", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="student-report-`+studentID+`.pdf"`)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(pdfBytes)))

	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

// writeJSONError writes a JSON error response
func writeJSONError(w http.ResponseWriter, statusCode int, message string, details ...string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := map[string]interface{}{
		"error": message,
	}
	if len(details) > 0 {
		response["details"] = details[0]
	}

	json.NewEncoder(w).Encode(response)
}
