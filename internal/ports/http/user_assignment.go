package http

import (
	"context"

	"github.com/review_service/internal/entities"
)

type UserAssignmentService interface {
	GetAssignmentStats(ctx context.Context, userID string) (entities.UserAssignment, error)
}
