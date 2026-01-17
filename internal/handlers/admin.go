package handlers

import (
	"html/template"
	"log"
	"net/http"

	"goblog/internal/middleware"
	"goblog/internal/services"
)

type AdminHandler struct {
	postService *services.PostService
	userService *services.UserService
	templates   *template.Template
}

func NewAdminHandler(postService *services.PostService, userService *services.UserService, templates *template.Template) *AdminHandler {
	return &AdminHandler{
		postService: postService,
		userService: userService,
		templates:   templates,
	}
}

// Dashboard displays the admin dashboard
func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	// Get statistics (simplified for now)
	// In production, you'd add methods to services to get these stats
	// For now, we'll use placeholder values
	totalPosts := 0
	totalUsers := 0

	data := map[string]interface{}{
		"Title":      "Dashboard",
		"User":       user,
		"TotalPosts": totalPosts,
		"TotalUsers": totalUsers,
	}

	if err := h.templates.ExecuteTemplate(w, "admin/dashboard.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
