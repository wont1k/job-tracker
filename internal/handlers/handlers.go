package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/wont1k/job-tracker/internal/middleware"
	"github.com/wont1k/job-tracker/internal/models"
)

type AuthService interface {
	Register(input models.CreateUsersInput) (*models.Users, error)
	Login(email, password string) (string, error)
}

type HandlersAuth struct {
	service AuthService
}

type ApplicationService interface {
	GetAll(userID int, status string) ([]models.Application, error)
	GetById(id int, userID int) (*models.Application, error)
	Create(input models.CreateApplicationInput, userID int) (*models.Application, error)
	Update(id int, input models.UpdateApplicationInput, userID int) (*models.Application, error)
	Delete(id int, userID int) error
}
type Handlers struct {
	service ApplicationService
}

type StageService interface {
	CreateAndUpdateStage(input models.CreateStageInput, applicationId int, userID int) (*models.Stage, error)
}
type HandlersStage struct {
	service StageService
}

func NewHandlers(service ApplicationService) *Handlers {
	return &Handlers{service: service}
}

func NewHandlersAuth(service AuthService) *HandlersAuth {
	return &HandlersAuth{service: service}
}
func NewHandlersStage(service StageService) *HandlersStage {
	return &HandlersStage{service: service}
}

func (h *HandlersAuth) Login(w http.ResponseWriter, r *http.Request) {
	var input models.LoginUsersInput
	if err := decodeJSON(r.Body, &input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payload")
		return
	}

	token, err := h.service.Login(input.Email, input.Password)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *HandlersAuth) Register(w http.ResponseWriter, r *http.Request) {
	var input models.CreateUsersInput
	if err := decodeJSON(r.Body, &input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	user, err := h.service.Register(input)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusCreated, user)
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
	status := r.URL.Query().Get("status")
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}
	applications, err := h.service.GetAll(userID, status)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, applications)
}

func (h *Handlers) GetApplicationById(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	application, err := h.service.GetById(id, userID)
	if err != nil {
		handleError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, application)
}

func (h *Handlers) CreateApplication(w http.ResponseWriter, r *http.Request) {
	var input models.CreateApplicationInput

	if err := decodeJSON(r.Body, &input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}
	application, err := h.service.Create(input, userID)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusCreated, application)
}

func (h *Handlers) UpdateApplication(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	var input models.UpdateApplicationInput
	if err := decodeJSON(r.Body, &input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}
	application, err := h.service.Update(id, input, userID)
	if err != nil {
		handleError(w, err)
		return
	}
	respondWithJSON(w, http.StatusOK, application)
}

func (h *Handlers) DeleteApplication(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}
	err = h.service.Delete(id, userID)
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
	case errors.Is(err, models.ErrUnauthorized):
		respondWithError(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, models.ErrConflict):
		respondWithError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("internal error", "err", err)
		respondWithError(w, http.StatusInternalServerError, "internal server error")
	}
}

func userIDFromRequest(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "unauthorized")
	}
	return userID, ok
}

func (h *HandlersStage) CreateAndUpdateStage(w http.ResponseWriter, r *http.Request) {
	var input models.CreateStageInput

	if err := decodeJSON(r.Body, &input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Application ID")
		return
	}
	userID, ok := userIDFromRequest(w, r)
	if !ok {
		return
	}

	stage, err := h.service.CreateAndUpdateStage(input, id, userID)
	if err != nil {
		handleError(w, err)
		return
	}

	respondWithJSON(w, http.StatusCreated, stage)
}

func decodeJSON(body io.Reader, input any) error {
	decoder := json.NewDecoder(body)
	if err := decoder.Decode(input); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("request body must contain a single JSON value")
	}
	return nil
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, http.StatusNotFound, "not found")
}

func MethodNotAllowed(allow string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allow)
		respondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
