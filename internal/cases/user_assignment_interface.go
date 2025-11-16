package cases

import (
	"context"

	"github.com/review_service/internal/entities"
)

type UserAssignmentRepo interface {
	GetAssignmentStats(ctx context.Context, userID string) (entities.UserAssignment, error)
}
