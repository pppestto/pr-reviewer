package http

import (
	"net/http"
	"reflect"

	"github.com/go-chi/chi"
	"github.com/pkg/errors"
	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/apperr"
	"github.com/review_service/pkg/dto"
)

type UserAssignmentHandler struct {
	userAssignmentService UserAssignmentService
}

func NewUserAssignmentHandler(userAssignmentService UserAssignmentService) (*UserAssignmentHandler, error) {
	if userAssignmentService == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(userAssignmentService)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &UserAssignmentHandler{userAssignmentService: userAssignmentService}, nil
}

func (h *UserAssignmentHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/{userID}", h.GetAssignmentStats)
	return r
}

func (h *UserAssignmentHandler) GetAssignmentStats(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")

	assignment, err := h.userAssignmentService.GetAssignmentStats(r.Context(), userID)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}
	}

	response := dto.UserAssignmentResponse{
		UserID:          assignment.ID,
		UserName:        assignment.UserName,
		AssignmentCount: assignment.Count,
	}

	writeJSON(w, http.StatusOK, response)
}
