package models

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleAdmin  UserRole = "admin"
	RoleEditor UserRole = "editor"
	RoleAuthor UserRole = "author"
)

type User struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"` // Never expose in JSON
	FullName     *string    `json:"full_name,omitempty"`
	Avatar       *string    `json:"avatar,omitempty"`
	Bio          *string    `json:"bio,omitempty"`
	Role         UserRole   `json:"role"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

// IsAdmin checks if user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsEditor checks if user has editor role or higher
func (u *User) IsEditor() bool {
	return u.Role == RoleAdmin || u.Role == RoleEditor
}

// CanEditPost checks if user can edit a specific post
func (u *User) CanEditPost(authorID uuid.UUID) bool {
	// Admins and editors can edit any post
	if u.IsEditor() {
		return true
	}
	// Authors can only edit their own posts
	return u.ID == authorID
}

// CanDeletePost checks if user can delete a specific post
func (u *User) CanDeletePost(authorID uuid.UUID) bool {
	// Only admins and editors can delete posts
	// Or authors can delete their own posts
	return u.IsEditor() || u.ID == authorID
}
