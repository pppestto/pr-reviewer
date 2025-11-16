package cases

import (
	"context"
	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/apperr"
	"math/rand"
	"net/http"
	"reflect"

	"github.com/pkg/errors"
)

type PRService struct {
	prRepo   PrRepo
	teamRepo TeamRepo
}

func NewPRService(prRepo PrRepo, teamRepo TeamRepo) (*PRService, error) {
	if prRepo == nil {
		return nil, entities.ErrInvalidInterface
	}

	dependencies := map[string]interface{}{
		"prRepo":   prRepo,
		"teamRepo": teamRepo,
	}

	for name, dep := range dependencies {
		val := reflect.ValueOf(dep)
		if val.Kind() == reflect.Ptr && val.IsNil() {
			return nil, errors.Wrapf(entities.ErrInvalidInterface, "dependency %s is nil", name)
		}
	}

	return &PRService{prRepo: prRepo, teamRepo: teamRepo}, nil
}

func (p *PRService) CreatePR(ctx context.Context, pr entities.PR) (entities.PR, error) {
	authorID := pr.AuthorID
	prID := pr.ID
	prName := pr.Name

	team, err := p.teamRepo.GetTeamByUID(ctx, authorID)
	if err != nil {
		return entities.PR{}, errors.Wrap(err, "failed to get team by id. service")
	}

	activeUsers := make([]entities.TeamMember, 0)
	for _, member := range team.Members {
		if member.IsActive && member.ID != authorID {
			activeUsers = append(activeUsers, member)
		}
	}

	shuffled := make([]entities.TeamMember, len(activeUsers))
	copy(shuffled, activeUsers)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	limit := 2
	if len(shuffled) < limit {
		limit = len(shuffled)
	}
	reviewers := shuffled[:limit]

	created, err := p.prRepo.CreatePR(ctx, prID, prName, authorID, reviewers)
	if err != nil {
		return entities.PR{}, errors.Wrap(err, "failed to create pr. service")
	}

	return created, nil
}

func (p *PRService) MergePR(ctx context.Context, prID string) (entities.PR, error) {
	pr, err := p.prRepo.GetPR(ctx, prID)
	if err != nil {
		return entities.PR{}, err
	}

	if pr.Status == "MERGED" {
		return pr, nil
	}

	return p.prRepo.MergePR(ctx, prID)
}

func (p *PRService) ReassignReviewers(ctx context.Context, prID, oldUserID string) (entities.PR, string, error) {
	pr, err := p.prRepo.GetPR(ctx, prID)
	if err != nil {
		return entities.PR{}, "", errors.Wrap(err, "failed to get pr. service")
	}

	if pr.Status == "MERGED" {
		return entities.PR{}, "", apperr.New("PR_MERGED", "cannot reassign on merged PR", http.StatusConflict)
	}

	team, err := p.teamRepo.GetTeamByUID(ctx, oldUserID)
	if err != nil {
		return entities.PR{}, "", errors.Wrap(err, "failed to get team by id. service")
	}

	activeUsers := make([]entities.TeamMember, 0)
	for _, member := range team.Members {
		if member.IsActive &&
			member.ID != pr.AuthorID &&
			member.ID != oldUserID &&
			!contains(pr.Reviewers, member.ID) {
			activeUsers = append(activeUsers, member)
		}
	}

	if len(activeUsers) == 0 {
		return entities.PR{}, "", apperr.New("NO_CANDIDATE", "no active replacement candidate in team", http.StatusConflict)
	}

	if !contains(pr.Reviewers, oldUserID) {
		return entities.PR{}, "", apperr.New("NOT_ASSIGNED", "reviewer is not assigned to this PR", http.StatusConflict)
	}

	idx := rand.Intn(len(activeUsers))
	newUserID := activeUsers[idx].ID

	updatedPR, err := p.prRepo.ReplaceReviewer(ctx, prID, oldUserID, newUserID)
	if err != nil {
		return entities.PR{}, "", errors.Wrap(err, "failed to reassign reviewers. service")
	}

	return updatedPR, newUserID, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
