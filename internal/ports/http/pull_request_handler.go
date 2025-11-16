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

type PRHandler struct {
	prService PRService
}

func NewPRHandler(prService PRService) (*PRHandler, error) {
	if prService == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(prService)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &PRHandler{prService: prService}, nil
}

func (h *PRHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/create", h.CreatePR)
	r.Post("/merge", h.MergePR)
	r.Post("/reassign", h.ReassignReviewer)
	return r
}

func (h *PRHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pr := entities.PR{
		ID:       req.PRID,
		Name:     req.PRName,
		AuthorID: req.AuthorID,
		Status:   "OPEN",
	}

	createdPR, err := h.prService.CreatePR(r.Context(), pr)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}

		if err.Error() == "PR id already exists" {
			writeErrorWithCode(w, http.StatusConflict, "PR_EXISTS", err.Error())
		} else {
			writeError(w, http.StatusNotFound, err.Error())
		}
		return
	}

	prResp := dto.PRResponse{
		ID:                createdPR.ID,
		Name:              createdPR.Name,
		AuthorID:          createdPR.AuthorID,
		Status:            createdPR.Status,
		AssignedReviewers: extractReviewerIDs(createdPR.Reviewers),
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"pr": prResp,
	})
}

func (h *PRHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	var req dto.MergePRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	mergedPR, err := h.prService.MergePR(r.Context(), req.PRID)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}

		writeError(w, http.StatusNotFound, "pr not found")
		return
	}

	prResp := dto.PRResponse{
		ID:                mergedPR.ID,
		Name:              mergedPR.Name,
		AuthorID:          mergedPR.AuthorID,
		Status:            mergedPR.Status,
		AssignedReviewers: extractReviewerIDs(mergedPR.Reviewers),
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"pr": prResp,
	})
}

func (h *PRHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req dto.ReassignReviewerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pr, newUserID, err := h.prService.ReassignReviewers(r.Context(), req.PRID, req.OldUserID)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			switch ae.Code {
			case "PR_MERGED", "NOT_ASSIGNED", "NO_CANDIDATE":
				writeErrorWithCode(w, http.StatusConflict, ae.Code, ae.Message)
				return
			default:
				writeErrorWithCode(w, ae.HTTPStatus, ae.Code, ae.Message)
				return
			}
		}

		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	prResp := dto.PRResponse{
		ID:                pr.ID,
		Name:              pr.Name,
		AuthorID:          pr.AuthorID,
		Status:            pr.Status,
		AssignedReviewers: extractReviewerIDs(pr.Reviewers),
	}

	writeJSON(w, http.StatusOK, dto.ReassignReviewerResponse{
		PR:         prResp,
		ReplacedBy: newUserID,
	})
}

func extractReviewerIDs(reviewers []string) []string {
	ids := make([]string, len(reviewers))
	copy(ids, reviewers)
	return ids
}
