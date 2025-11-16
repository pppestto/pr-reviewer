package cases

import (
	"context"
	"math/rand"
	"reflect"

	"github.com/review_service/internal/entities"
	"github.com/review_service/pkg/dto"

	"github.com/pkg/errors"
)

type TeamService struct {
	teamRepo TeamRepo
	prRepo   PrRepo
}

func NewTeamService(teamRepo TeamRepo) (*TeamService, error) {
	if teamRepo == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(teamRepo)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &TeamService{teamRepo: teamRepo}, nil
}

func (t *TeamService) CreateTeam(ctx context.Context, team entities.Team) (entities.Team, error) {
	team, err := t.teamRepo.CreateTeam(ctx, team)
	if err != nil {
		return entities.Team{}, errors.Wrap(err, "failed to create/update team")
	}

	return team, nil
}

func (t *TeamService) GetTeam(ctx context.Context, name string) (entities.Team, error) {
	team, err := t.teamRepo.GetTeam(ctx, name)
	if err != nil {
		return entities.Team{}, errors.Wrap(err, "failed to get team")
	}

	return team, nil
}

func (t *TeamService) DeactivateTeamMembers(ctx context.Context, teamName string, userIDs []string, isActive bool) (dto.BulkDeactivateResponse, error) {
	response := dto.BulkDeactivateResponse{
		DeactivatedUsers:    []string{},
		ReassignedPRs:       []dto.ReassignmentResult{},
		FailedReassignments: []dto.FailedReassignment{},
	}

	team, err := t.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		return response, err
	}

	validUserIDs := t.filterUsersInTeam(team, userIDs)
	if len(validUserIDs) == 0 {
		return response, errors.New("no valid users found in team")
	}

	if err := t.teamRepo.BulkSetActive(ctx, validUserIDs, isActive); err != nil {
		return response, err
	}
	response.DeactivatedUsers = validUserIDs

	openPRs, err := t.prRepo.GetOpenPRsWithReviewers(ctx, validUserIDs)
	if err != nil {
		return response, err
	}

	for _, pr := range openPRs {
		for _, reviewer := range pr.Reviewers {
			if contains(validUserIDs, reviewer) {
				candidates := make([]entities.TeamMember, 0)
				for _, member := range team.Members {
					if member.IsActive &&
						member.ID != pr.AuthorID &&
						member.ID != reviewer &&
						!t.isUserReviewer(pr, member.ID) {
						candidates = append(candidates, member)
					}
				}

				if len(candidates) == 0 {
					response.FailedReassignments = append(response.FailedReassignments, dto.FailedReassignment{
						PRID:        pr.ID,
						OldReviewer: reviewer,
						Reason:      "no active replacement candidate in team",
					})
					continue
				}

				rand.Shuffle(len(candidates), func(i, j int) {
					candidates[i], candidates[j] = candidates[j], candidates[i]
				})
				newReviewer := candidates[0]

				_, err = t.prRepo.ReplaceReviewer(ctx, pr.ID, reviewer, newReviewer.ID)
				if err != nil {
					response.FailedReassignments = append(response.FailedReassignments, dto.FailedReassignment{
						PRID:        pr.ID,
						OldReviewer: reviewer,
						Reason:      err.Error(),
					})
					continue
				}

				response.ReassignedPRs = append(response.ReassignedPRs, dto.ReassignmentResult{
					PRID:        pr.ID,
					OldReviewer: reviewer,
					NewReviewer: newReviewer.ID,
				})
			}
		}
	}

	return response, nil
}

func (s *TeamService) filterUsersInTeam(team entities.Team, userIDs []string) []string {
	validUserIDs := make([]string, 0)
	teamUserMap := make(map[string]bool)

	// Создаем мапу пользователей команды для быстрого поиска
	for _, member := range team.Members {
		teamUserMap[member.ID] = true
	}

	// Фильтруем только тех пользователей, которые есть в команде
	for _, userID := range userIDs {
		if teamUserMap[userID] {
			validUserIDs = append(validUserIDs, userID)
		}
	}

	return validUserIDs
}

func (s *TeamService) isUserReviewer(pr entities.PR, userID string) bool {
	for _, reviewer := range pr.Reviewers {
		if reviewer == userID {
			return true
		}
	}
	return false
}
