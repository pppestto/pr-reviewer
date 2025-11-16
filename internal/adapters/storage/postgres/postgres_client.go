package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/pkg/errors"
)

type PgxStorage struct {
	pool *pgxpool.Pool
}

func NewPgxClient(ctx context.Context, dsn string) (*PgxStorage, error) {
	attempts := 5
	delay := 3 * time.Second
	for i := 0; i < attempts; i++ {
		pool, err := pgxpool.Connect(ctx, dsn)
		if err == nil {
			return &PgxStorage{pool: pool}, nil
		}

		select {
		case <-ctx.Done():
			return nil, errors.Wrap(ctx.Err(), "context canceled while connecting to database")
		default:
		}

		time.Sleep(delay)
	}

	return nil, errors.Wrap(errors.New("connection error"), "pgxpool.ConnectConfig")
}

func (c *PgxStorage) Close() {
	c.pool.Close()
}

// Pool returns underlying pgxpool.Pool instance for repository constructors.
func (c *PgxStorage) Pool() *pgxpool.Pool {
	return c.pool
}
