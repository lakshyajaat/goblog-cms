package services

import (
	"context"
	"encoding/json"

	"goblog/internal/cache"
	"goblog/internal/database"
	"goblog/internal/models"
	"goblog/internal/utils"

	"github.com/google/uuid"
)

type PostService struct {
	db    *database.DB
	cache *cache.Cache
}

func NewPostService(db *database.DB, cache *cache.Cache) *PostService {
	return &PostService{
		db:    db,
		cache: cache,
	}
}

// ListPosts retrieves paginated list of published posts
func (s *PostService) ListPosts(ctx context.Context, page, perPage int) ([]models.PostListItem, *utils.Pagination, error) {
	// Try cache first
	cacheKey := cache.PostsPageKey(page)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var posts []models.PostListItem
		if err := json.Unmarshal([]byte(cached), &posts); err == nil {
			// Get total count for pagination
			var total int
			err := s.db.Pool.QueryRow(ctx, `
				SELECT COUNT(*) FROM posts 
				WHERE status = 'published' AND published_at <= NOW() AND deleted_at IS NULL
			`).Scan(&total)
			if err == nil {
				pagination := utils.NewPagination(page, perPage, total)
				return posts, pagination, nil
			}
		}
	}

	// Get total count
	var total int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM posts 
		WHERE status = 'published' AND published_at <= NOW() AND deleted_at IS NULL
	`).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	pagination := utils.NewPagination(page, perPage, total)

	// Get posts
	query := `
		SELECT 
			p.id, p.title, p.slug, p.excerpt, p.featured_image, p.status, 
			p.view_count, p.published_at, p.created_at,
			u.full_name as author_name,
			c.name as category_name
		FROM posts p
		JOIN users u ON p.author_id = u.id
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.status = 'published' AND p.published_at <= NOW() AND p.deleted_at IS NULL
		ORDER BY p.published_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.Pool.Query(ctx, query, pagination.PerPage, pagination.Offset)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var posts []models.PostListItem
	for rows.Next() {
		var post models.PostListItem
		err := rows.Scan(
			&post.ID, &post.Title, &post.Slug, &post.Excerpt, &post.FeaturedImage,
			&post.Status, &post.ViewCount, &post.PublishedAt, &post.CreatedAt,
			&post.AuthorName, &post.CategoryName,
		)
		if err != nil {
			return nil, nil, err
		}
		posts = append(posts, post)
	}

	// Cache the results
	if jsonData, err := json.Marshal(posts); err == nil {
		s.cache.Set(ctx, cacheKey, jsonData, 0)
	}

	return posts, pagination, nil
}

// GetPostBySlug retrieves a single post by slug
func (s *PostService) GetPostBySlug(ctx context.Context, slug string) (*models.Post, error) {
	// Try cache first
	cacheKey := cache.PostKey(slug)
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != "" {
		var post models.Post
		if err := json.Unmarshal([]byte(cached), &post); err == nil {
			return &post, nil
		}
	}

	query := `
		SELECT 
			p.id, p.title, p.slug, p.content, p.excerpt, p.featured_image, p.status,
			p.author_id, p.category_id, p.view_count, p.meta_title, p.meta_description,
			p.created_at, p.updated_at, p.published_at, p.deleted_at,
			u.id as author_id, u.username, u.email, u.full_name, u.avatar, u.bio, u.role,
			c.id as cat_id, c.name as cat_name, c.slug as cat_slug
		FROM posts p
		JOIN users u ON p.author_id = u.id
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.slug = $1 AND p.deleted_at IS NULL
	`

	var post models.Post
	var author models.User
	var category models.Category
	var catID *uuid.UUID

	err := s.db.Pool.QueryRow(ctx, query, slug).Scan(
		&post.ID, &post.Title, &post.Slug, &post.Content, &post.Excerpt, &post.FeaturedImage,
		&post.Status, &post.AuthorID, &post.CategoryID, &post.ViewCount,
		&post.MetaTitle, &post.MetaDescription,
		&post.CreatedAt, &post.UpdatedAt, &post.PublishedAt, &post.DeletedAt,
		&author.ID, &author.Username, &author.Email, &author.FullName, &author.Avatar,
		&author.Bio, &author.Role,
		&catID, &category.Name, &category.Slug,
	)
	if err != nil {
		return nil, err
	}

	post.Author = &author
	if catID != nil {
		category.ID = *catID
		post.Category = &category
	}

	// Get tags
	tags, err := s.getPostTags(ctx, post.ID)
	if err == nil {
		post.Tags = tags
	}

	// Cache the result
	if jsonData, err := json.Marshal(post); err == nil {
		s.cache.Set(ctx, cacheKey, jsonData, 0)
	}

	return &post, nil
}

func (s *PostService) getPostTags(ctx context.Context, postID uuid.UUID) ([]models.Tag, error) {
	query := `
		SELECT t.id, t.name, t.slug, t.created_at
		FROM tags t
		JOIN post_tags pt ON t.id = pt.tag_id
		WHERE pt.post_id = $1
		ORDER BY t.name
	`

	rows, err := s.db.Pool.Query(ctx, query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []models.Tag
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Slug, &tag.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// IncrementViewCount increments the view counter for a post
func (s *PostService) IncrementViewCount(ctx context.Context, postID uuid.UUID) error {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE posts SET view_count = view_count + 1 WHERE id = $1
	`, postID)
	return err
}

// SearchPosts performs full-text search on posts
func (s *PostService) SearchPosts(ctx context.Context, query string, page, perPage int) ([]models.PostListItem, *utils.Pagination, error) {
	// Get total count
	var total int
	err := s.db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM posts 
		WHERE status = 'published' AND published_at <= NOW() AND deleted_at IS NULL
		AND search_vector @@ plainto_tsquery('english', $1)
	`, query).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	pagination := utils.NewPagination(page, perPage, total)

	// Get posts
	searchQuery := `
		SELECT 
			p.id, p.title, p.slug, p.excerpt, p.featured_image, p.status, 
			p.view_count, p.published_at, p.created_at,
			u.full_name as author_name,
			c.name as category_name,
			ts_rank(p.search_vector, plainto_tsquery('english', $1)) as rank
		FROM posts p
		JOIN users u ON p.author_id = u.id
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.status = 'published' AND p.published_at <= NOW() AND p.deleted_at IS NULL
		AND p.search_vector @@ plainto_tsquery('english', $1)
		ORDER BY rank DESC, p.published_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.db.Pool.Query(ctx, searchQuery, query, pagination.PerPage, pagination.Offset)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var posts []models.PostListItem
	for rows.Next() {
		var post models.PostListItem
		var rank float64
		err := rows.Scan(
			&post.ID, &post.Title, &post.Slug, &post.Excerpt, &post.FeaturedImage,
			&post.Status, &post.ViewCount, &post.PublishedAt, &post.CreatedAt,
			&post.AuthorName, &post.CategoryName, &rank,
		)
		if err != nil {
			return nil, nil, err
		}
		posts = append(posts, post)
	}

	return posts, pagination, nil
}

// InvalidateCaches invalidates all post-related caches
func (s *PostService) InvalidateCaches(ctx context.Context) error {
	// Invalidate all post caches
	if err := s.cache.DeletePattern(ctx, "posts:*"); err != nil {
		return err
	}
	if err := s.cache.DeletePattern(ctx, "post:*"); err != nil {
		return err
	}
	return nil
}
