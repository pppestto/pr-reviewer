package http

import (
	"context"

	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/dto"
)

type TeamService interface {
	CreateTeam(ctx context.Context, team entities.Team) (entities.Team, error)
	GetTeam(ctx context.Context, name string) (entities.Team, error)
	DeactivateTeamMembers(ctx context.Context, teamName string, userIDs []string, isActive bool) (dto.BulkDeactivateResponse, error)
}
