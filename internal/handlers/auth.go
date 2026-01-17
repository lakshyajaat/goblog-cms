package handlers

import (
	"html/template"
	"log"
	"net/http"

	"goblog/internal/middleware"
	"goblog/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
	templates   *template.Template
}

func NewAuthHandler(authService *services.AuthService, templates *template.Template) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		templates:   templates,
	}
}

// LoginPage displays the login form
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// If already logged in, redirect to dashboard
	if user := middleware.GetUser(r.Context()); user != nil {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}

	// Generate CSRF token
	csrfToken, _ := services.GenerateCSRFToken()

	data := map[string]interface{}{
		"Title":     "Login",
		"CSRFToken": csrfToken,
	}

	if err := h.templates.ExecuteTemplate(w, "admin/login.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Login handles login form submission
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	sessionID, user, err := h.authService.Login(r.Context(), username, password)
	if err != nil {
		log.Printf("Login failed: %v", err)

		// Generate new CSRF token
		csrfToken, _ := services.GenerateCSRFToken()

		data := map[string]interface{}{
			"Title":     "Login",
			"Error":     "Invalid username or password",
			"CSRFToken": csrfToken,
		}

		h.templates.ExecuteTemplate(w, "admin/login.html", data)
		return
	}

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400, // 24 hours
	})

	log.Printf("User %s logged in successfully", user.Username)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get session cookie
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// Delete session from database
		h.authService.DeleteSession(r.Context(), cookie.Value)
	}

	// Clear session cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
