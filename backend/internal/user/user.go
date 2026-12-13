// Package user provides user realted services.
package user

import "time"

// Role
type Role string

const (
	roleAdmin Role = "admin"
	roleUser  Role = "user"
	roleHost  Role = "role"
)

// Status
type stripeOnboardingStatus string

const (
	stripeOnboardingStatusPending   stripeOnboardingStatus = "pending"
	stripeOnboardingStatusCompleted stripeOnboardingStatus = "completed"
)

type approvalStatus string

const (
	approvalStatusPending   approvalStatus = "pending"
	approvalStatusCompleted approvalStatus = "completed"
	approvalStatusRejected  approvalStatus = "rejected"
)

// Structs
type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Role      Role
	UpdatedOn time.Time
	CreatedOn time.Time
}

type Host struct {
	User
	ContactEmail           string
	StripeAccountID        string
	StripeOnboardingStatus stripeOnboardingStatus
	ApprovalStatus         approvalStatus
	ApprovedOn             time.Time
}

type CreateUser struct {
	Name     string
	Email    string
	Password string
	Role     Role
}

type CreateHost struct {
	ContactEmail           string
	StripeAccountID        string
	StripeOnboardingStatus stripeOnboardingStatus
}
