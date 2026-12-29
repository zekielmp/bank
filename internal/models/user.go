package models

import (
	"time"
)

// User represents a user in the system.
type User struct {
	ID        uint      `json:"id" `
	Email     string    `json:"email"`
	Password  string    `json:"-" `
	FirstName string    `json:"first_name" `
	LastName  string    `json:"last_name" `
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active" `
	Role      UserRole  `json:"role" `
	CreatedAt time.Time `json:"created_at" `
	UpdatedAt time.Time `json:"updated_at" `
	DeletedAt time.Time `json:"deleted_at"`

	// Relationships
	RefreshTokens []RefreshToken `json:"-"`
}

// UserRole represents the role of a user in the system.
type UserRole string

// UserRole constants
const (
	UserRoleCustomer UserRole = "customer"
	UserRoleAdmin    UserRole = "admin"
)

// RefreshToken represents a refresh token for user authentication.
type RefreshToken struct {
	ID        uint      `json:"id"`
	Token     string    `json:"token" `
	UserID    uint      `json:"user_id" `
	ExpiresAt time.Time `json:"expires_at" `
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	User User `json:"-"`
}
