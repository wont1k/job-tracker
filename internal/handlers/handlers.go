package handlers

import (
	"encoding/json"
	"errors"
	"github.com/wont1k/job-tracker/internal/models"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type ApplicationService interface {
	GetAll() ([]models.Application, error)
	GetById(id int) (*models.Application, error)
	Create(input models.CreateApplicationInput) (*models.Application, error)
	Update(id int, input models.UpdateApplicationInput) (*models.Application, error)
	Delete(id int) error
}
type Handlers struct {
	service ApplicationService
}

func NewHandlers(service ApplicationService) *Handlers {
	return &Handlers{service: service}
}
func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}

func (h *Handlers) GetAllApplication(w http.ResponseWriter, r *http.Request) {
	applications, err := h.service.GetAll()
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, applications)
}

func (h *Handlers) GetApplicationById(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/applications/"), "/")
	idStr := pathParts[0]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	application, err := h.service.GetById(id)
	if err != nil {
		handleError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, application)
}

func (h *Handlers) CreateApplication(w http.ResponseWriter, r *http.Request) {
	var input models.CreateApplicationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	application, err := h.service.Create(input)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusCreated, application)
}

func (h *Handlers) UpdateApplication(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/applications/"), "/")
	idStr := pathParts[0]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	var input models.UpdateApplicationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	application, err := h.service.Update(id, input)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, application)
}

func (h *Handlers) DeleteApplication(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/applications/"), "/")
	idStr := pathParts[0]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	err = h.service.Delete(id)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "success"})
}
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		respondWithError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrValidation):
		respondWithError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		slog.Error("internal error", "err", err)
		respondWithError(w, http.StatusInternalServerError, "internal server error")
	}
}
