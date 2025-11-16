package entities

import (
	"errors"
	"time"
)

type PR struct {
	ID        string
	Name      string
	AuthorID  string
	Status    string
	Reviewers []string
	CreatedAt time.Time
	MergedAt  time.Time
}

func NewPR(id, name, author, status string, reviewers []string, createdAt, mergedAt time.Time) (*PR, error) {
	if id == "" {
		return nil, errors.New("PR ID cannot be empty")
	}
	if name == "" {
		return nil, errors.New("PR name cannot be empty")
	}
	if author == "" {
		return nil, errors.New("PR author cannot be empty")
	}
	if status != "OPEN" && status != "MERGED" {
		return nil, errors.New("PR status must be OPEN or MERGED")
	}
	if reviewers == nil {
		return nil, errors.New("PR reviewers cannot be nil")
	}
	if len(reviewers) > 2 {
		return nil, errors.New("PR cannot have more than 2 reviewers")
	}
	if mergedAt.Before(createdAt) && !mergedAt.IsZero() {
		return nil, errors.New("PR mergedAt cannot be before createdAt")
	}

	return &PR{
		ID:        id,
		Name:      name,
		AuthorID:  author,
		Status:    status,
		Reviewers: reviewers,
		CreatedAt: createdAt,
		MergedAt:  mergedAt,
	}, nil
}
