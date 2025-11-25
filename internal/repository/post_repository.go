package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sqlite3 "github.com/mattn/go-sqlite3"

	"github.com/aminshahid573/portfolio_server/internal/models"
)

var (
	ErrPostNotFound      = errors.New("post not found")
	ErrPostAlreadyExists = errors.New("post with this slug already exists")
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create creates a new post
func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	query := `
		INSERT INTO posts (slug, title, excerpt, date, tags, content)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query,
		post.Slug,
		post.Title,
		post.Excerpt,
		post.Date,
		post.Tags,
		post.Content,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrPostAlreadyExists
		}
		return fmt.Errorf("failed to create post: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	post.ID = id
	return nil
}

// GetByID retrieves a post by ID
func (r *PostRepository) GetByID(ctx context.Context, id int64) (*models.Post, error) {
	query := `
		SELECT id, slug, title, excerpt, date, tags, content, created_at, updated_at
		FROM posts
		WHERE id = ?
	`

	post, err := scanPost(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post by id: %w", err)
	}

	return post, nil
}

// GetBySlug retrieves a post by slug
func (r *PostRepository) GetBySlug(ctx context.Context, slug string) (*models.Post, error) {
	query := `
		SELECT id, slug, title, excerpt, date, tags, content, created_at, updated_at
		FROM posts
		WHERE slug = ?
	`

	post, err := scanPost(r.db.QueryRowContext(ctx, query, slug))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPostNotFound
		}
		return nil, fmt.Errorf("failed to get post by slug: %w", err)
	}

	return post, nil
}

// Update updates a post
func (r *PostRepository) Update(ctx context.Context, post *models.Post) error {
	query := `
		UPDATE posts
		SET slug = ?, title = ?, excerpt = ?, date = ?, tags = ?, content = ?
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, query,
		post.Slug,
		post.Title,
		post.Excerpt,
		post.Date,
		post.Tags,
		post.Content,
		post.ID,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return ErrPostAlreadyExists
		}
		return fmt.Errorf("failed to update post: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrPostNotFound
	}

	return nil
}

// Delete deletes a post
func (r *PostRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM posts WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return ErrPostNotFound
	}

	return nil
}

// List retrieves posts with pagination, sorted by date
func (r *PostRepository) List(ctx context.Context, limit, offset int) ([]*models.Post, error) {
	query := `
		SELECT id, slug, title, excerpt, date, tags, content, created_at, updated_at
		FROM posts
		ORDER BY date DESC, created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate posts: %w", err)
	}

	return posts, nil
}

// ListByTag retrieves posts by tag with pagination
func (r *PostRepository) ListByTag(ctx context.Context, tag string, limit, offset int) ([]*models.Post, error) {
	query := `
		SELECT id, slug, title, excerpt, date, tags, content, created_at, updated_at
		FROM posts
		WHERE EXISTS (
			SELECT 1
			FROM json_each(posts.tags)
			WHERE json_each.value = ?
		)
		ORDER BY date DESC, created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, tag, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts by tag: %w", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate posts by tag: %w", err)
	}

	return posts, nil
}

// Count returns the total number of posts
func (r *PostRepository) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM posts`

	var count int64
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to count posts: %w", err)
	}

	return count, nil
}

// Helper function to check for unique constraint errors
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}

	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		return sqliteErr.Code == sqlite3.ErrConstraint && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique
	}

	return false
}

type postScanner interface {
	Scan(dest ...any) error
}

func scanPost(scanner postScanner) (*models.Post, error) {
	post := &models.Post{}
	var excerpt sql.NullString

	if err := scanner.Scan(
		&post.ID,
		&post.Slug,
		&post.Title,
		&excerpt,
		&post.Date,
		&post.Tags,
		&post.Content,
		&post.CreatedAt,
		&post.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if excerpt.Valid {
		post.Excerpt = &excerpt.String
	} else {
		post.Excerpt = nil
	}

	return post, nil
}
