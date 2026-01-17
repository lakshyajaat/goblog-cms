package models

import (
	"time"

	"github.com/google/uuid"
)

type PostStatus string

const (
	StatusDraft     PostStatus = "draft"
	StatusPublished PostStatus = "published"
	StatusScheduled PostStatus = "scheduled"
)

type Post struct {
	ID              uuid.UUID  `json:"id"`
	Title           string     `json:"title"`
	Slug            string     `json:"slug"`
	Content         string     `json:"content"`
	Excerpt         *string    `json:"excerpt,omitempty"`
	FeaturedImage   *string    `json:"featured_image,omitempty"`
	Status          PostStatus `json:"status"`
	AuthorID        uuid.UUID  `json:"author_id"`
	Author          *User      `json:"author,omitempty"`
	CategoryID      *uuid.UUID `json:"category_id,omitempty"`
	Category        *Category  `json:"category,omitempty"`
	Tags            []Tag      `json:"tags,omitempty"`
	ViewCount       int        `json:"view_count"`
	MetaTitle       *string    `json:"meta_title,omitempty"`
	MetaDescription *string    `json:"meta_description,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	PublishedAt     *time.Time `json:"published_at,omitempty"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

// IsPublished checks if post is published
func (p *Post) IsPublished() bool {
	return p.Status == StatusPublished && p.PublishedAt != nil && p.PublishedAt.Before(time.Now())
}

// GetMetaTitle returns meta title or falls back to title
func (p *Post) GetMetaTitle() string {
	if p.MetaTitle != nil && *p.MetaTitle != "" {
		return *p.MetaTitle
	}
	return p.Title
}

// GetMetaDescription returns meta description or falls back to excerpt
func (p *Post) GetMetaDescription() string {
	if p.MetaDescription != nil && *p.MetaDescription != "" {
		return *p.MetaDescription
	}
	if p.Excerpt != nil {
		return *p.Excerpt
	}
	return ""
}

// PostListItem is a lighter version of Post for list views
type PostListItem struct {
	ID            uuid.UUID  `json:"id"`
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Excerpt       *string    `json:"excerpt,omitempty"`
	FeaturedImage *string    `json:"featured_image,omitempty"`
	Status        PostStatus `json:"status"`
	AuthorName    string     `json:"author_name"`
	CategoryName  *string    `json:"category_name,omitempty"`
	ViewCount     int        `json:"view_count"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}
