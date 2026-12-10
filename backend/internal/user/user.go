// Package user provides user realted services.
package user

import "time"

// Enums

type RoleType int

const (
	ADMIN RoleType = iota
	USER
	HOST
)

type StripeOnboardingStatus int

const (
	StripeOnboardingStatusPending StripeOnboardingStatus = iota
	StripeOnboardingStatusCompleted
)

type ApprovalStatus int

const (
	ApprovalStatusPending ApprovalStatus = iota
	ApprovalStatusCompleted
	ApprovalStatusRejected
)

// Structs

type Role struct {
	ID          string
	Name        RoleType
	Description string
}

type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Role      Role
	CreatedOn time.Time
}

type Host struct {
	User
	Contact                string
	StripeAccountID        string
	StripeOnboardingStatus StripeOnboardingStatus
	ApprovalStatus         ApprovalStatus
	ReviewedOn             time.Time
	CreatedOn              time.Time
}

type CreateUser struct {
	Name string
	Email string
	Password string
	Role Role
}

type CreateHost struct {
	CreateUser
	Contact string
}
