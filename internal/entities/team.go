package entities

import "errors"

type Team struct {
	TeamName string
	Members  []TeamMember
}

func NewTeam(name string, members []TeamMember) (*Team, error) {
	if name == "" {
		return nil, errors.New("Team name cannot be empty")
	}
	if members == nil {
		return nil, errors.New("Team members cannot be nil")
	}

	return &Team{
		TeamName: name,
		Members:  members,
	}, nil
}
