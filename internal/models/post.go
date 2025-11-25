package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Post struct {
	ID        int64   `json:"id"`
	Slug      string  `json:"slug"`
	Title     string  `json:"title"`
	Excerpt   *string `json:"excerpt,omitempty"`
	Date      string  `json:"date"`
	Tags      Tags    `json:"tags"`
	Content   string  `json:"content"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// Tags is a custom type for JSON array stored as TEXT in SQLite
type Tags []string

// Scan implements sql.Scanner interface
func (t *Tags) Scan(value interface{}) error {
	if value == nil {
		*t = []string{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("failed to scan Tags: expected []byte or string, got %T", value)
	}

	return json.Unmarshal(bytes, t)
}

// Value implements driver.Valuer interface
func (t Tags) Value() (driver.Value, error) {
	if t == nil {
		return "[]", nil
	}
	b, err := json.Marshal(t)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Tags: %w", err)
	}
	return string(b), nil
}

// CreatePostInput represents input for creating a post
type CreatePostInput struct {
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Excerpt *string  `json:"excerpt,omitempty"`
	Date    string   `json:"date"`
	Tags    []string `json:"tags"`
	Content string   `json:"content"`
}

// UpdatePostInput represents input for updating a post
type UpdatePostInput struct {
	Slug    *string  `json:"slug,omitempty"`
	Title   *string  `json:"title,omitempty"`
	Excerpt *string  `json:"excerpt,omitempty"`
	Date    *string  `json:"date,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Content *string  `json:"content,omitempty"`
}

// Validate validates CreatePostInput
func (i *CreatePostInput) Validate() error {
	if i.Slug == "" {
		return fmt.Errorf("slug is required")
	}
	if len(i.Slug) > 255 {
		return fmt.Errorf("slug must be less than 255 characters")
	}
	if i.Title == "" {
		return fmt.Errorf("title is required")
	}
	if len(i.Title) > 500 {
		return fmt.Errorf("title must be less than 500 characters")
	}
	if i.Date == "" {
		return fmt.Errorf("date is required")
	}
	if err := ValidateDate(i.Date); err != nil {
		return err
	}
	if i.Content == "" {
		return fmt.Errorf("content is required")
	}
	if i.Tags == nil {
		i.Tags = []string{}
	}
	return nil
}

// ValidateDate checks if date is in valid ISO 8601 format (YYYY-MM-DD)
func ValidateDate(dateStr string) error {
	_, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
	}
	return nil
}
