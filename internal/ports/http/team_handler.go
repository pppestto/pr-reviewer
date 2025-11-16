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

type TeamHandler struct {
	teamService TeamService
}

func NewTeamHandler(teamService TeamService) (*TeamHandler, error) {
	if teamService == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(teamService)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &TeamHandler{teamService: teamService}, nil
}

func (h *TeamHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/add", h.CreateTeam)
	r.Get("/get", h.GetTeam)
	r.Post("/{teamName}/deacivate", h.DeactivateTeamMembers)
	return r
}

func (h *TeamHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	team := entities.Team{
		TeamName: req.TeamName,
		Members:  convertToTeamMembers(req.Members),
	}

	createdTeam, err := h.teamService.CreateTeam(r.Context(), team)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}

		if err.Error() == "team already exists" {
			writeErrorWithCode(w, http.StatusBadRequest, "TEAM_EXISTS", "team already exists")
		} else {
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	teamResp := dto.TeamResponse{
		TeamName: createdTeam.TeamName,
		Members:  convertToTeamMemberDTOs(createdTeam.Members),
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"team": teamResp,
	})
}

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		writeError(w, http.StatusBadRequest, "team_name is required")
		return
	}

	team, err := h.teamService.GetTeam(r.Context(), teamName)
	if err != nil {
		writeError(w, http.StatusNotFound, "team not found")
		return
	}

	teamResp := dto.TeamResponse{
		TeamName: team.TeamName,
		Members:  convertToTeamMemberDTOs(team.Members),
	}

	writeJSON(w, http.StatusOK, teamResp)
}

func (h *TeamHandler) DeactivateTeamMembers(w http.ResponseWriter, r *http.Request) {
	teamName := chi.URLParam(r, "teamName")

	var req dto.BulkDeactivateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	team, err := h.teamService.DeactivateTeamMembers(r.Context(), teamName, req.UserIDs, req.IsActive)
	if err != nil {
		var ae *apperr.AppError
		if errors.As(err, &ae) {
			apperr.WriteAppError(w, err)
			return
		}
		writeError(w, http.StatusNotFound, "team not found")
		return
	}

	writeJSON(w, http.StatusOK, team)

}

func convertToTeamMembers(members []dto.TeamMember) []entities.TeamMember {
	result := make([]entities.TeamMember, len(members))
	for i, m := range members {
		result[i] = entities.TeamMember{
			ID:       m.ID,
			UserName: m.UserName,
			IsActive: m.IsActive,
		}
	}
	return result
}

func convertToTeamMemberDTOs(members []entities.TeamMember) []dto.TeamMember {
	result := make([]dto.TeamMember, len(members))
	for i, m := range members {
		result[i] = dto.TeamMember{
			ID:       m.ID,
			UserName: m.UserName,
			IsActive: m.IsActive,
		}
	}
	return result
}
