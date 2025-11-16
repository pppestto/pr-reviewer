package postgres

import (
	"context"
	"errors"
	"net/http"

	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/apperr"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	pkgerrors "github.com/pkg/errors"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUesrRepo(pool *pgxpool.Pool) (*UserRepo, error) {
	if pool == nil {
		return nil, entities.ErrInvalidInterface
	}

	return &UserRepo{pool: pool}, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, userID string) (entities.User, error) {
	var user entities.User

	err := r.pool.QueryRow(ctx, `
		SELECT id, username, team_name, is_active 
		FROM users 
		WHERE id = $1`, userID).Scan(
		&user.ID, &user.UserName, &user.TeamName, &user.IsActive)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.User{}, apperr.New("NOT_FOUND", "user not found", http.StatusNotFound)
		}
		return entities.User{}, pkgerrors.Wrap(err, "db")
	}

	return user, nil
}

func (r *UserRepo) SetIsActive(ctx context.Context, userID string, active bool) (entities.User, error) {
	// 1. Обновляем активность пользователя
	_, err := r.pool.Exec(ctx, `
		UPDATE users 
		SET is_active = $1 
		WHERE id = $2`, active, userID)
	if err != nil {
		return entities.User{}, err
	}

	// 2. Возвращаем обновленного пользователя
	return r.GetUserByID(ctx, userID)
}

func (r *UserRepo) GetUserReviewPRs(ctx context.Context, userID string) ([]entities.PR, error) {
	// 1. Проверяем что пользователь существует
	_, err := r.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Получаем PR где пользователь назначен ревьюером (только основные поля)
	rows, err := r.pool.Query(ctx, `
		SELECT pr.id, pr.name, pr.author_id, pr.status
		FROM pull_requests pr
		JOIN pr_reviewers prr ON pr.id = prr.pr_id
		WHERE prr.user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []entities.PR
	for rows.Next() {
		var pr entities.PR

		err := rows.Scan(
			&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status)
		if err != nil {
			return nil, err
		}

		// НЕ получаем reviewers, created_at, merged_at
		// Это будет преобразовано в PullRequestShort в сервисе

		prs = append(prs, pr)
	}

	return prs, nil
}

// func (r *UserRepo) getPRReviewers(ctx context.Context, prID string) ([]entities.TeamMember, error) {
// 	rows, err := r.pool.Query(ctx, `
// 		SELECT u.id, u.username, u.is_active
// 		FROM pr_reviewers pr
// 		JOIN users u ON pr.user_id = u.id
// 		WHERE pr.pr_id = $1`, prID)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var reviewers []entities.TeamMember
// 	for rows.Next() {
// 		var reviewer entities.TeamMember
// 		err := rows.Scan(&reviewer.ID, &reviewer.UserName, &reviewer.IsActive)
// 		if err != nil {
// 			return nil, err
// 		}
// 		reviewers = append(reviewers, reviewer)
// 	}

// 	return reviewers, nil
// }
