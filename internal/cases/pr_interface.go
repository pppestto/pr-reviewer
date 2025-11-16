package cases

import (
	"context"

	"github.com/review_service/internal/entities"
)

type PrRepo interface {
	CreatePR(ctx context.Context, prID string, prName string, authorID string, reviewers []entities.TeamMember) (entities.PR, error)
	GetPR(ctx context.Context, prID string) (entities.PR, error)
	MergePR(ctx context.Context, id string) (entities.PR, error)
	ReplaceReviewer(ctx context.Context, prID string, oldUserID string, newUserID string) (entities.PR, error)
	GetOpenPRsWithReviewers(ctx context.Context, validUserIDs []string) ([]entities.PR, error)
}
