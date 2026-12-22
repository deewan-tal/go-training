// internal/alarm/handler.go

package alarm

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Alarm struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

type CreateAlarmRequest struct {
	Network  string `json:"network"`
	Severity string `json:"severity"`
}

func (h *Handler) GetAlarm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	alarm, err := h.service.GetAlarm(r.Context(), id)
	if err != nil {
		http.Error(w, "alarm not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alarm)
}

func CreateAlarm(w http.ResponseWriter, r *http.Request) {
	var req CreateAlarmRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "alarm created",
	})
}
