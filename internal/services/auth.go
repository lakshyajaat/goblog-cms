package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"goblog/internal/database"
	"goblog/internal/models"
	"goblog/internal/utils"

	"github.com/google/uuid"
)

type AuthService struct {
	db              *database.DB
	userService     *UserService
	sessionDuration time.Duration
}

func NewAuthService(db *database.DB, userService *UserService, sessionDuration time.Duration) *AuthService {
	return &AuthService{
		db:              db,
		userService:     userService,
		sessionDuration: sessionDuration,
	}
}

// Login authenticates a user and creates a session
func (s *AuthService) Login(ctx context.Context, username, password string) (string, *models.User, error) {
	// Get user by username or email
	user, err := s.userService.GetByUsername(ctx, username)
	if err != nil {
		// Try email
		user, err = s.userService.GetByEmail(ctx, username)
		if err != nil {
			return "", nil, fmt.Errorf("invalid credentials")
		}
	}

	// Check password
	if err := utils.CheckPassword(user.PasswordHash, password); err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	// Create session
	sessionID, err := s.createSession(ctx, user.ID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}

	return sessionID, user, nil
}

// createSession creates a new session for a user
func (s *AuthService) createSession(ctx context.Context, userID uuid.UUID) (string, error) {
	// Generate session ID
	sessionID, err := generateSessionID()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(s.sessionDuration)
	data := map[string]interface{}{
		"user_id": userID,
	}
	jsonData, _ := json.Marshal(data)

	query := `
		INSERT INTO sessions (id, user_id, data, expires_at)
		VALUES ($1, $2, $3, $4)
	`

	_, err = s.db.Pool.Exec(ctx, query, sessionID, userID, jsonData, expiresAt)
	if err != nil {
		return "", err
	}

	return sessionID, nil
}

// ValidateSession validates a session and returns the user
func (s *AuthService) ValidateSession(ctx context.Context, sessionID string) (*models.User, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session ID is required")
	}

	// Get session
	var userID uuid.UUID
	var expiresAt time.Time

	query := `
		SELECT user_id, expires_at 
		FROM sessions 
		WHERE id = $1
	`

	err := s.db.Pool.QueryRow(ctx, query, sessionID).Scan(&userID, &expiresAt)
	if err != nil {
		return nil, fmt.Errorf("invalid session")
	}

	// Check if expired
	if time.Now().After(expiresAt) {
		// Delete expired session
		s.DeleteSession(ctx, sessionID)
		return nil, fmt.Errorf("session expired")
	}

	// Get user
	user, err := s.userService.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

// DeleteSession deletes a session (logout)
func (s *AuthService) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := s.db.Pool.Exec(ctx, "DELETE FROM sessions WHERE id = $1", sessionID)
	return err
}

// CleanupExpiredSessions removes expired sessions
func (s *AuthService) CleanupExpiredSessions(ctx context.Context) error {
	_, err := s.db.Pool.Exec(ctx, "DELETE FROM sessions WHERE expires_at < NOW()")
	return err
}

// generateSessionID generates a random session ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// GenerateCSRFToken generates a CSRF token
func GenerateCSRFToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
