package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

var Roles = []string{RoleOwner, RoleAdmin, RoleMember}

type Team struct {
	ID        int64     `json:"id"`
	OwnerID   int64     `json:"owner_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Owner   *User        `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_id"`
	Members []TeamMember `json:"members,omitzero" model:"has_many"`
}

type TeamMember struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team *Team `json:"team,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (m *TeamMember) IsOwner() bool {
	return m.Role == RoleOwner
}

func (m *TeamMember) IsAdmin() bool {
	return m.Role == RoleAdmin || m.Role == RoleOwner
}

// MemberRole returns the user's role in the team, and false when they are not a member.
func MemberRole(ctx context.Context, teamID, userID int64) (string, bool, error) {
	member, err := model.Query[TeamMember]().
		Where("team_id", "=", teamID).
		Where("user_id", "=", userID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return "", false, nil
		}

		return "", false, err
	}

	return member.Role, true, nil
}

func IsTeamMember(ctx context.Context, teamID, userID int64) (bool, error) {
	return model.Query[TeamMember]().
		Where("team_id", "=", teamID).
		Where("user_id", "=", userID).
		Exists(ctx)
}

func TeamIDsFor(ctx context.Context, userID int64) ([]int64, error) {
	return model.Query[TeamMember]().Where("user_id", "=", userID).Pluck[int64](ctx, "team_id")
}

func ViewTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		member, err := IsTeamMember(ctx, team.ID, user.ID)
		if err != nil {
			return err
		}
		if !member {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(true)
	}
}

func UpdateTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, member, err := MemberRole(ctx, team.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(member && (role == RoleOwner || role == RoleAdmin))
	}
}

func DeleteTeam(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, member, err := MemberRole(ctx, team.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(member && role == RoleOwner)
	}
}

func ManageTeamMembers(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, member, err := MemberRole(ctx, team.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(member && (role == RoleOwner || role == RoleAdmin))
	}
}

func AssignTeamRoles(team *Team) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		role, member, err := MemberRole(ctx, team.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(member && role == RoleOwner)
	}
}
