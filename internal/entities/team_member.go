package entities

import "errors"

type TeamMember struct {
	ID       string
	UserName string
	IsActive bool
}

func NewTeamMember(id, userName string, isActive bool) (*TeamMember, error) {
	if id == "" {
		return nil, errors.New("TeamMember ID cannot be empty")
	}
	if userName == "" {
		return nil, errors.New("TeamMember username cannot be empty")
	}

	return &TeamMember{
		ID:       id,
		UserName: userName,
		IsActive: isActive,
	}, nil
}
