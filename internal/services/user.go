package services

import (
	"context"
	"fmt"

	"goblog/internal/database"
	"goblog/internal/models"
	"goblog/internal/utils"

	"github.com/google/uuid"
)

type UserService struct {
	db         *database.DB
	bcryptCost int
}

func NewUserService(db *database.DB, bcryptCost int) *UserService {
	return &UserService{
		db:         db,
		bcryptCost: bcryptCost,
	}
}

// GetByID retrieves a user by ID
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, avatar, bio, role, 
		       created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`

	var user models.User
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.Avatar, &user.Bio, &user.Role,
		&user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetByUsername retrieves a user by username
func (s *UserService) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, avatar, bio, role, 
		       created_at, updated_at, deleted_at
		FROM users
		WHERE username = $1 AND deleted_at IS NULL
	`

	var user models.User
	err := s.db.Pool.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.Avatar, &user.Bio, &user.Role,
		&user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetByEmail retrieves a user by email
func (s *UserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, full_name, avatar, bio, role, 
		       created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`

	var user models.User
	err := s.db.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.FullName, &user.Avatar, &user.Bio, &user.Role,
		&user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Create creates a new user
func (s *UserService) Create(ctx context.Context, username, email, password, fullName string, role models.UserRole) (*models.User, error) {
	// Validate input
	if !utils.ValidateRequired(username) || !utils.ValidateRequired(email) || !utils.ValidateRequired(password) {
		return nil, fmt.Errorf("username, email, and password are required")
	}

	if !utils.ValidateEmail(email) {
		return nil, fmt.Errorf("invalid email format")
	}

	if !utils.ValidatePasswordStrength(password) {
		return nil, fmt.Errorf("password must be at least 8 characters")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(password, s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Insert user
	query := `
		INSERT INTO users (username, email, password_hash, full_name, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	var user models.User
	user.Username = username
	user.Email = email
	user.PasswordHash = hashedPassword
	if fullName != "" {
		user.FullName = &fullName
	}
	user.Role = role

	err = s.db.Pool.QueryRow(ctx, query, username, email, hashedPassword, fullName, role).Scan(
		&user.ID, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

// List retrieves all users
func (s *UserService) List(ctx context.Context) ([]models.User, error) {
	query := `
		SELECT id, username, email, full_name, avatar, bio, role, created_at, updated_at
		FROM users
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := s.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.FullName,
			&user.Avatar, &user.Bio, &user.Role, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
