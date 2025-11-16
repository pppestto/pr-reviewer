package dto

type UserResponse struct {
	ID       string `json:"user_id"`
	UserName string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type PullRequestShortResponse struct {
	ID       string `json:"pull_request_id"`
	Name     string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
	Status   string `json:"status"`
}

type TeamResponse struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

type PRResponse struct {
	ID                string   `json:"pull_request_id"`
	Name              string   `json:"pull_request_name"`
	AuthorID          string   `json:"author_id"`
	Status            string   `json:"status"`
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt         string   `json:"createdAt,omitempty"`
	MergedAt          string   `json:"mergedAt,omitempty"`
}

type ReassignReviewerResponse struct {
	PR         PRResponse `json:"pr"`
	ReplacedBy string     `json:"replaced_by"`
}

type UserAssignmentResponse struct {
	UserID          string `json:"user_id"`
	UserName        string `json:"user_name"`
	AssignmentCount int    `json:"assignment_count"`
}

type BulkDeactivateResponse struct {
	DeactivatedUsers    []string             `json:"deactivated_users"`
	ReassignedPRs       []ReassignmentResult `json:"reassigned_prs"`
	FailedReassignments []FailedReassignment `json:"failed_reassignments,omitempty"`
}

type ReassignmentResult struct {
	PRID        string `json:"pr_id"`
	OldReviewer string `json:"old_reviewer"`
	NewReviewer string `json:"new_reviewer"`
}

type FailedReassignment struct {
	PRID        string `json:"pr_id"`
	OldReviewer string `json:"old_reviewer"`
	Reason      string `json:"reason"`
}
