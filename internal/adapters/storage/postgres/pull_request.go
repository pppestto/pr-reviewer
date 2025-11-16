package postgres

import (
	"context"
	"errors"
	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/apperr"
	"net/http"
	"time"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	pkgerrors "github.com/pkg/errors"
)

type PrRepo struct {
	pool *pgxpool.Pool
}

func NewPrRepo(pool *pgxpool.Pool) (*PrRepo, error) {
	if pool == nil {
		return nil, entities.ErrInvalidInterface
	}

	return &PrRepo{pool: pool}, nil
}

func (r *PrRepo) CreatePR(ctx context.Context, prID, prName, authorID string, reviewers []entities.TeamMember) (entities.PR, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return entities.PR{}, err
	}
	defer tx.Rollback(ctx)

	// 1. Проверяем что PR не существует
	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pull_requests WHERE id = $1)", prID).Scan(&exists)
	if err != nil {
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}
	if exists {
		return entities.PR{}, apperr.New("PR_EXISTS", "PR id already exists", http.StatusConflict)
	}

	// 2. Проверяем что автор существует и активен
	var authorActive bool
	err = tx.QueryRow(ctx, "SELECT is_active FROM users WHERE id = $1", authorID).Scan(&authorActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.PR{}, apperr.New("NOT_FOUND", "author not found", http.StatusNotFound)
		}
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}
	if !authorActive {
		return entities.PR{}, apperr.New("NOT_FOUND", "author is not active", http.StatusNotFound)
	}

	// 3. Создаем PR
	_, err = tx.Exec(ctx, `
		INSERT INTO pull_requests (id, name, author_id, status, created_at) 
		VALUES ($1, $2, $3, 'OPEN', $4)`,
		prID, prName, authorID, time.Now())
	if err != nil {
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}

	// 4. Добавляем ревьюеров
	for _, reviewer := range reviewers {
		_, err = tx.Exec(ctx, `
			INSERT INTO pr_reviewers (pr_id, user_id) 
			VALUES ($1, $2)`,
			prID, reviewer.ID)
		if err != nil {
			return entities.PR{}, err
		}
	}

	// 5. Коммитим транзакцию
	if err := tx.Commit(ctx); err != nil {
		return entities.PR{}, err
	}

	// 6. Возвращаем созданный PR
	return r.GetPR(ctx, prID)
}

func (r *PrRepo) GetPR(ctx context.Context, prID string) (entities.PR, error) {
	var pr entities.PR
	var createdAt, mergedAt *time.Time

	// Получаем основную информацию о PR (created_at/merged_at могут быть NULL)
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, author_id, status, created_at, merged_at 
		FROM pull_requests WHERE id = $1`, prID).Scan(
		&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &createdAt, &mergedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.PR{}, apperr.New("NOT_FOUND", "PR not found", http.StatusNotFound)
		}
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}

	if createdAt != nil {
		pr.CreatedAt = *createdAt
	}
	if mergedAt != nil {
		pr.MergedAt = *mergedAt
	}

	// Получаем ревьюеров
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.username, u.is_active 
		FROM pr_reviewers pr
		JOIN users u ON pr.user_id = u.id
		WHERE pr.pr_id = $1`, prID)
	if err != nil {
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}
	defer rows.Close()

	for rows.Next() {
		var reviewer entities.TeamMember
		err := rows.Scan(&reviewer.ID, &reviewer.UserName, &reviewer.IsActive)
		if err != nil {
			return entities.PR{}, err
		}
		pr.Reviewers = append(pr.Reviewers, reviewer.ID)
	}

	return pr, nil
}

func (r *PrRepo) MergePR(ctx context.Context, prID string) (entities.PR, error) {
	// 1. Получаем текущий PR
	pr, err := r.GetPR(ctx, prID)
	if err != nil {
		return entities.PR{}, err
	}

	// 2. Если уже мерджен - возвращаем как есть (идемпотентность)
	if pr.Status == "MERGED" {
		return pr, nil
	}

	// 3. Обновляем статус
	_, err = r.pool.Exec(ctx, `
		UPDATE pull_requests 
		SET status = 'MERGED', merged_at = $1 
		WHERE id = $2`,
		time.Now(), prID)
	if err != nil {
		return entities.PR{}, err
	}

	// 4. Возвращаем обновленный PR
	return r.GetPR(ctx, prID)
}

func (r *PrRepo) ReplaceReviewer(ctx context.Context, prID, oldUserID, newUserID string) (entities.PR, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return entities.PR{}, err
	}
	defer tx.Rollback(ctx)

	// 1. Удаляем старого ревьюера
	tag, err := tx.Exec(ctx, `
		DELETE FROM pr_reviewers 
		WHERE pr_id = $1 AND user_id = $2`,
		prID, oldUserID)
	if err != nil {
		return entities.PR{}, err
	}
	if tag.RowsAffected() == 0 {
		return entities.PR{}, apperr.New("NOT_ASSIGNED", "reviewer is not assigned to this PR", http.StatusConflict)
	}

	// 2. Добавляем нового ревьюера
	_, err = tx.Exec(ctx, `
		INSERT INTO pr_reviewers (pr_id, user_id) 
		VALUES ($1, $2)`,
		prID, newUserID)
	if err != nil {
		return entities.PR{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return entities.PR{}, pkgerrors.Wrap(err, "db")
	}

	return r.GetPR(ctx, prID)
}

func (r *PrRepo) GetOpenPRsWithReviewers(ctx context.Context, userIDs []string) ([]entities.PR, error) {
	query := `
        SELECT DISTINCT pr.id, pr.name, pr.author_id, pr.status, pr.created_at, pr.merged_at,
               prr.user_id, u.name
        FROM pull_requests pr
        JOIN pr_reviewers prr ON pr.id = prr.pr_id
        LEFT JOIN users u ON prr.user_id = u.id
        WHERE pr.status = 'OPEN' 
        AND prr.user_id = ANY($1)
        ORDER BY pr.id
    `

	rows, err := r.pool.Query(ctx, query, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prsMap := make(map[string]*entities.PR)
	var prs []entities.PR

	for rows.Next() {
		var prID, prName, authorID, status, reviewerID string
		var reviewerName *string
		var createdAt, mergedAt *time.Time

		err := rows.Scan(&prID, &prName, &authorID, &status, &createdAt, &mergedAt, &reviewerID, &reviewerName)
		if err != nil {
			return nil, err
		}

		// Если PR еще не обработан
		if _, exists := prsMap[prID]; !exists {
			pr := entities.PR{
				ID:       prID,
				Name:     prName,
				AuthorID: authorID,
				Status:   status,
			}

			if createdAt != nil {
				pr.CreatedAt = *createdAt
			}
			if mergedAt != nil {
				pr.MergedAt = *mergedAt
			}

			prsMap[prID] = &pr
			prs = append(prs, pr)
		}

		// Добавляем ревьюера
		if reviewerName != nil {
			reviewer := entities.TeamMember{
				ID: reviewerID,
			}
			prsMap[prID].Reviewers = append(prsMap[prID].Reviewers, reviewer.ID)
		}
	}

	return prs, nil
}

func (r *PrRepo) getPRReviewers(ctx context.Context, prID string) ([]entities.TeamMember, error) {
	query := `
		SELECT u.id, u.username, u.is_active
		FROM pr_reviewers pr
		JOIN users u ON pr.user_id = u.id
		WHERE pr.pr_id = $1
	`

	rows, err := r.pool.Query(ctx, query, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviewers []entities.TeamMember
	for rows.Next() {
		var reviewer entities.TeamMember
		err := rows.Scan(&reviewer.ID, &reviewer.UserName, &reviewer.IsActive)
		if err != nil {
			return nil, err
		}
		reviewers = append(reviewers, reviewer)
	}

	return reviewers, nil
}
