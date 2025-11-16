package cases

import (
	"context"
	"github.com/review_service/internal/entities"
)

type TeamRepo interface {
	CreateTeam(ctx context.Context, team entities.Team) (entities.Team, error)
	GetTeam(ctx context.Context, name string) (entities.Team, error)
	GetTeamByUID(ctx context.Context, userID string) (entities.Team, error)
	BulkSetActive(ctx context.Context, userIDs []string, isActive bool) error
}
