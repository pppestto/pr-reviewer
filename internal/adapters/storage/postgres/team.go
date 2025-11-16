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

type TeamRepo struct {
	pool *pgxpool.Pool
}

func NewTeamRepo(pool *pgxpool.Pool) (*TeamRepo, error) {
	if pool == nil {
		return nil, entities.ErrInvalidInterface
	}

	return &TeamRepo{pool: pool}, nil
}

func (r *TeamRepo) CreateTeam(ctx context.Context, team entities.Team) (entities.Team, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return entities.Team{}, err
	}
	defer tx.Rollback(ctx)

	// 1. Проверяем существует ли команда
	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)", team.TeamName).Scan(&exists)
	if err != nil {
		return entities.Team{}, pkgerrors.Wrap(err, "db")
	}

	if !exists {
		// Если не существует — создаём команду
		_, err = tx.Exec(ctx, "INSERT INTO teams (name) VALUES ($1)", team.TeamName)
		if err != nil {
			return entities.Team{}, err
		}
	}
	// В любом случае — добавляем/обновляем участников
	for _, member := range team.Members {
		var userExists bool
		err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", member.ID).Scan(&userExists)
		if err != nil {
			return entities.Team{}, err
		}
		if userExists {
			_, err = tx.Exec(ctx, `
				UPDATE users SET username = $1, is_active = $2, team_name = $3 
				WHERE id = $4`,
				member.UserName, member.IsActive, team.TeamName, member.ID)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO users (id, username, is_active, team_name) 
				VALUES ($1, $2, $3, $4)`,
				member.ID, member.UserName, member.IsActive, team.TeamName)
		}
		if err != nil {
			return entities.Team{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return entities.Team{}, err
	}

	return r.GetTeam(ctx, team.TeamName)
}

func (r *TeamRepo) GetTeam(ctx context.Context, name string) (entities.Team, error) {
	var team entities.Team

	// 1. Проверяем что команда существует
	var exists bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)", name).Scan(&exists)
	if err != nil {
		return entities.Team{}, err
	}
	if !exists {
		return entities.Team{}, apperr.New("NOT_FOUND", "team not found", http.StatusNotFound)
	}

	team.TeamName = name

	// 2. Получаем участников команды
	rows, err := r.pool.Query(ctx, `
		SELECT id, username, is_active 
		FROM users 
		WHERE team_name = $1`, name)
	if err != nil {
		return entities.Team{}, pkgerrors.Wrap(err, "db")
	}
	defer rows.Close()

	for rows.Next() {
		var member entities.TeamMember
		err := rows.Scan(&member.ID, &member.UserName, &member.IsActive)
		if err != nil {
			return entities.Team{}, err
		}
		team.Members = append(team.Members, member)
	}

	return team, nil
}

func (r *TeamRepo) GetTeamByUID(ctx context.Context, userID string) (entities.Team, error) {
	// 1. Получаем команду пользователя
	var teamName string
	err := r.pool.QueryRow(ctx, "SELECT team_name FROM users WHERE id = $1", userID).Scan(&teamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entities.Team{}, apperr.New("NOT_FOUND", "user not found", http.StatusNotFound)
		}
		return entities.Team{}, pkgerrors.Wrap(err, "db")
	}

	// 2. Получаем полную информацию о команде
	return r.GetTeam(ctx, teamName)
}

func (r *TeamRepo) BulkSetActive(ctx context.Context, userIDs []string, isActive bool) error {
	query := `UPDATE users SET is_active = $1 WHERE id = ANY($2)`
	_, err := r.pool.Exec(ctx, query, isActive, userIDs)
	return err
}
