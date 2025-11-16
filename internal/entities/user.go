package entities

import "errors"

type User struct {
	ID       string
	UserName string
	TeamName string
	IsActive bool
}

func NewUser(id, userName, teamName string, isActive bool) (*User, error) {
	if id == "" {
		return nil, errors.New("User ID cannot be empty")
	}
	if userName == "" {
		return nil, errors.New("User username cannot be empty")
	}
	if teamName == "" {
		return nil, errors.New("User teamName cannot be empty")
	}

	return &User{
		ID:       id,
		UserName: userName,
		TeamName: teamName,
		IsActive: isActive,
	}, nil
}
