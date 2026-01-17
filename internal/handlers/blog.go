package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"goblog/internal/middleware"
	"goblog/internal/services"

	"github.com/go-chi/chi/v5"
)

type BlogHandler struct {
	postService *services.PostService
	templates   *template.Template
}

func NewBlogHandler(postService *services.PostService, templates *template.Template) *BlogHandler {
	return &BlogHandler{
		postService: postService,
		templates:   templates,
	}
}

// Home displays the homepage with latest posts
func (h *BlogHandler) Home(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	posts, pagination, err := h.postService.ListPosts(r.Context(), page, 10)
	if err != nil {
		log.Printf("Error fetching posts: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":      "Home",
		"Posts":      posts,
		"Pagination": pagination,
		"User":       middleware.GetUser(r.Context()),
	}

	if err := h.templates.ExecuteTemplate(w, "blog/home.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// ViewPost displays a single post
func (h *BlogHandler) ViewPost(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	post, err := h.postService.GetPostBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Increment view count (async, ignore errors)
	go h.postService.IncrementViewCount(r.Context(), post.ID)

	data := map[string]interface{}{
		"Title": post.Title,
		"Post":  post,
		"User":  middleware.GetUser(r.Context()),
	}

	if err := h.templates.ExecuteTemplate(w, "blog/post.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Search displays search results
func (h *BlogHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	posts, pagination, err := h.postService.SearchPosts(r.Context(), query, page, 10)
	if err != nil {
		log.Printf("Error searching posts: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Title":      "Search Results",
		"Query":      query,
		"Posts":      posts,
		"Pagination": pagination,
		"User":       middleware.GetUser(r.Context()),
	}

	if err := h.templates.ExecuteTemplate(w, "blog/search.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// Health check endpoint
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
