package http

import (
	"context"

	"github.com/review_service/internal/entities"
)

type PRService interface {
	CreatePR(ctx context.Context, pr entities.PR) (entities.PR, error)
	MergePR(ctx context.Context, id string) (entities.PR, error)
	ReassignReviewers(ctx context.Context, prID string, oldUserID string) (entities.PR, string, error)
}
