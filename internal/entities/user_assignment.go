package entities

import "errors"

type UserAssignment struct {
	ID       string
	UserName string
	Count    int
}

func NewUserAssignment(id, username string, count int) (*UserAssignment, error) {
	if id == "" {
		return nil, errors.New("UserAssignment ID cannot be empty")
	}
	if username == "" {
		return nil, errors.New("UserAssignment username cannot be empty")
	}
	if count < 0 {
		return nil, errors.New("UserAssignment count cannot be negative")
	}

	return &UserAssignment{
		ID:       id,
		UserName: username,
		Count:    count,
	}, nil
}
