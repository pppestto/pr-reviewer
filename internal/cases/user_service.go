package cases

import (
	"context"
	"github.com/review_service/internal/entities"
	"reflect"

	"github.com/pkg/errors"
)

type UserService struct {
	userRepo UserRepo
}

func NewUSerService(userRepo UserRepo) (*UserService, error) {
	if userRepo == nil {
		return nil, entities.ErrInvalidInterface
	}

	val := reflect.ValueOf(userRepo)
	if val.Kind() == reflect.Ptr && val.IsNil() {
		return nil, entities.ErrInvalidInterface
	}

	return &UserService{userRepo: userRepo}, nil
}

func (u *UserService) SetIsActive(ctx context.Context, userID string, active bool) (entities.User, error) {
	user, err := u.userRepo.SetIsActive(ctx, userID, active)
	if err != nil {
		return entities.User{}, errors.Wrap(err, "failed to set activity. service")
	}

	return user, nil
}
func (u *UserService) GetUserReviewPRs(ctx context.Context, userID string) ([]entities.PR, error) {
	userReviewPRs, err := u.userRepo.GetUserReviewPRs(ctx, userID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get PRs. service")
	}

	return userReviewPRs, nil
}
