package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"

	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/apperr"
	"github.com/review_service/pkg/dto"

	"github.com/go-chi/chi"
)

type UserHandler struct {
	userService UserService
}

func NewUserHandler(userService UserService) (*UserHandler, error) {
	if userService == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(userService)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &UserHandler{userService: userService}, nil
}

func (h *UserHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/setIsActive", h.SetIsActive)
	r.Get("/getReview", h.GetUserReviewPRs)
	return r
}

func (h *UserHandler) SetIsActive(w http.ResponseWriter, r *http.Request) {
	var req dto.SetUserActiveRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.userService.SetIsActive(r.Context(), req.ID, req.IsActive)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}

		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	userResp := dto.UserResponse{
		ID:       user.ID,
		UserName: user.UserName,
		TeamName: user.TeamName,
		IsActive: user.IsActive,
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user": userResp,
	})
}

func (h *UserHandler) GetUserReviewPRs(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	prs, err := h.userService.GetUserReviewPRs(r.Context(), userID)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}

		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	shortPRs := make([]dto.PullRequestShortResponse, len(prs))
	for i, pr := range prs {
		shortPRs[i] = dto.PullRequestShortResponse{
			ID:       pr.ID,
			Name:     pr.Name,
			AuthorID: pr.AuthorID,
			Status:   pr.Status,
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": shortPRs,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    getErrorCode(status),
			"message": message,
		},
	})
}

func writeErrorWithCode(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	})
}

func getErrorCode(status int) string {
	switch status {
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	default:
		return "INTERNAL_ERROR"
	}
}
