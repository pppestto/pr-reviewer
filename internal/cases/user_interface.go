package cases

import (
	"context"
	"github.com/review_service/internal/entities"
)

type UserRepo interface {
	SetIsActive(ctx context.Context, userID string, active bool) (entities.User, error)
	GetUserReviewPRs(ctx context.Context, userID string) ([]entities.PR, error)
	GetUserByID(ctx context.Context, userID string) (entities.User, error)
}
