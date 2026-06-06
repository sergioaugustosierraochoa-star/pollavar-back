package domain

import "time"

type UserRole string

const (
	UserRoleParticipant UserRole = "participant"
	UserRolePoolAdmin   UserRole = "pool_admin"
	UserRoleSuperAdmin  UserRole = "superadmin"
)

type User struct {
	ID                 string
	Name               string
	Username           string
	Email              string
	Role               UserRole
	MustChangePassword bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type UserCredentials struct {
	UserID       string
	PasswordHash string
	UpdatedAt    time.Time
}
