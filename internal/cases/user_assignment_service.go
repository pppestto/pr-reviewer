package cases

import (
	"context"
	"reflect"

	"github.com/review_service/internal/entities"
)

type UserAssignmentService struct {
	userAssignmentRepo UserAssignmentRepo
}

func NewUserAssignmentService(userAssignmentRepo UserAssignmentRepo) (*UserAssignmentService, error) {

	if userAssignmentRepo == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(userAssignmentRepo)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &UserAssignmentService{
		userAssignmentRepo: userAssignmentRepo,
	}, nil
}

func (u *UserAssignmentService) GetAssignmentStats(ctx context.Context, userID string) (entities.UserAssignment, error) {
	assignment, err := u.userAssignmentRepo.GetAssignmentStats(ctx, userID)
	if err != nil {
		return entities.UserAssignment{}, err
	}
	return assignment, nil
}
