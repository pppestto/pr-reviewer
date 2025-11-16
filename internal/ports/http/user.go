package http

import (
	"context"
	"github.com/review_service/internal/entities"
)

type UserService interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (entities.User, error)
	GetUserReviewPRs(ctx context.Context, userID string) ([]entities.PR, error)
}
