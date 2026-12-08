package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
)

const (
	SeverityLow      = "low"
	SeverityMedium   = "medium"
	SeverityHigh     = "high"
	SeverityCritical = "critical"

	StatusOpen          = "open"
	StatusAcknowledged  = "acknowledged"
	StatusInvestigating = "investigating"
	StatusResolved      = "resolved"
	StatusClosed        = "closed"
)

var Severities = []string{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
var Statuses = []string{StatusOpen, StatusAcknowledged, StatusInvestigating, StatusResolved, StatusClosed}
var Categories = []string{"general", "outage", "security", "performance", "billing", "data"}

func (i *Incident) Number() string {
	return fmt.Sprintf("INC-%04d", i.ID)
}

var severityRank = map[string]int{SeverityCritical: 4, SeverityHigh: 3, SeverityMedium: 2, SeverityLow: 1}

func SeverityRank(severity string) int {
	return severityRank[severity]
}

func SLAWindow(severity string) time.Duration {
	switch severity {
	case SeverityCritical:
		return 4 * time.Hour
	case SeverityHigh:
		return 8 * time.Hour
	case SeverityMedium:
		return 24 * time.Hour
	default:
		return 72 * time.Hour
	}
}

var transitions = map[string][]string{
	StatusOpen:          {StatusAcknowledged, StatusResolved},
	StatusAcknowledged:  {StatusInvestigating, StatusResolved},
	StatusInvestigating: {StatusResolved},
	StatusResolved:      {StatusClosed, StatusOpen},
	StatusClosed:        {StatusOpen},
}

func CanTransition(from, to string) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}

	return false
}

type Incident struct {
	ID             int64      `json:"id"`
	TeamID         int64      `json:"team_id" search:"filterable"`
	UserID         int64      `json:"user_id"`
	AssigneeID     *int64     `json:"assignee_id"`
	Title          string     `json:"title" search:"text,weight=3"`
	Description    string     `json:"description" search:"fulltext"`
	Category       string     `json:"category" db:",default" search:"filterable"`
	Severity       string     `json:"severity" db:",default" search:"filterable"`
	Status         string     `json:"status" db:",default" search:"filterable"`
	AcknowledgedAt *time.Time `json:"acknowledged_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	SLADueAt       *time.Time `json:"sla_due_at"`
	EscalatedAt    *time.Time `json:"escalated_at"`
	Postmortem     *string    `json:"postmortem"`
	DuplicateOfID  *int64     `json:"duplicate_of_id"`
	CreatedAt      time.Time  `json:"created_at" search:"filterable,sortable"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Team     *Team         `json:"team,omitzero" model:"belongs_to"`
	User     *User         `json:"user,omitzero" model:"belongs_to"`
	Assignee *User         `json:"assignee,omitzero" model:"belongs_to"`
	Comments []Comment     `json:"comments,omitzero" model:"has_many"`
	Activity []Activity    `json:"activity,omitzero" model:"has_many"`
	Tags     []IncidentTag `json:"tags,omitzero" model:"has_many"`
}

func (i *Incident) IsOpen() bool {
	return i.Status == StatusOpen
}

func (i *Incident) IsResolved() bool {
	return i.Status == StatusResolved || i.Status == StatusClosed
}

func ViewIncident(incident *Incident) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		member, err := IsTeamMember(ctx, incident.TeamID, user.ID)
		if err != nil {
			return err
		}
		if !member {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(true)
	}
}

func UpdateIncident(incident *Incident) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, member, err := MemberRole(ctx, incident.TeamID, user.ID)
		if err != nil {
			return err
		}
		if !member {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(user.ID == incident.UserID || role == RoleOwner || role == RoleAdmin)
	}
}

func DeleteIncident(incident *Incident) auth.Ability[User] {
	return UpdateIncident(incident)
}
