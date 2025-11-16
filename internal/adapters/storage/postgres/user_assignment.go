package postgres

import (
	"context"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/review_service/internal/entities"
)

type UserAssignmentRepo struct {
	pool *pgxpool.Pool
}

func NewUserAssignmentRepo(pool *pgxpool.Pool) (*UserAssignmentRepo, error) {
	if pool == nil {
		return nil, entities.ErrInvalidInterface
	}
	return &UserAssignmentRepo{pool: pool}, nil
}

func (r *UserAssignmentRepo) GetAssignmentStats(ctx context.Context, userID string) (entities.UserAssignment, error) {
	var assignment entities.UserAssignment

	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.username, COUNT(pr.user_id) as assignment_count
		FROM users u
		LEFT JOIN pr_reviewers pr ON u.id = pr.user_id
		WHERE u.id = $1
		GROUP BY u.id, u.username
	`, userID).Scan(&assignment.ID, &assignment.UserName, &assignment.Count)

	if err != nil {
		if err == pgx.ErrNoRows {
			return entities.UserAssignment{}, nil // Пользователь не найден
		}
		return entities.UserAssignment{}, err
	}

	return assignment, nil
}
