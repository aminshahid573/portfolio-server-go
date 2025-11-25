package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/aminshahid573/portfolio_server/internal/models"
	"github.com/aminshahid573/portfolio_server/internal/repository"
	"github.com/aminshahid573/portfolio_server/internal/utils"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type postsResponse struct {
	Posts []*models.Post `json:"posts"`
}

type PostHandler struct {
	repo *repository.PostRepository
}

func NewPostHandler(repo *repository.PostRepository) *PostHandler {
	return &PostHandler{repo: repo}
}

// Public endpoints - no auth required

// ListPosts returns all posts with pagination
func (h *PostHandler) ListPosts(w http.ResponseWriter, r *http.Request) {
	if !utils.EnsureMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()

	// Parse query parameters
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))

	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	includeTotal := true
	switch strings.ToLower(query.Get("include_total")) {
	case "0", "false":
		includeTotal = false
	}

	posts, err := h.repo.List(ctx, limit, offset)
	if err != nil {
		log.Printf("Error listing posts: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}

	var total interface{}
	if includeTotal {
		count, err := h.repo.Count(ctx)
		if err != nil {
			log.Printf("Error counting posts: %v", err)
			writeError(w, http.StatusInternalServerError, "Failed to count posts")
			return
		}
		total = count
	}

	writeSuccess(w, http.StatusOK, postsResponse{Posts: posts}, responseMeta(limit, offset, total))
}

// GetPost returns a single post by slug
func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	if !utils.EnsureMethod(w, r, http.MethodGet) {
		return
	}

	slug, err := slugFromPath(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.repo.GetBySlug(r.Context(), slug)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		log.Printf("Error getting post: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch post")
		return
	}

	writeSuccess(w, http.StatusOK, post, nil)
}

// Admin endpoints - auth required

// CreatePost creates a new post (admin only)
func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if !utils.EnsureMethod(w, r, http.MethodPost) {
		return
	}

	var input models.CreatePostInput
	if err := utils.DecodeJSONBody(w, r, &input, maxBodyBytes); err != nil {
		log.Printf("Invalid create post payload: %v", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Validate input
	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	post := &models.Post{
		Slug:    input.Slug,
		Title:   input.Title,
		Excerpt: input.Excerpt,
		Date:    input.Date,
		Tags:    input.Tags,
		Content: input.Content,
	}

	if err := h.repo.Create(r.Context(), post); err != nil {
		if errors.Is(err, repository.ErrPostAlreadyExists) {
			writeError(w, http.StatusConflict, "Post with this slug already exists")
			return
		}
		log.Printf("Error creating post: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to create post")
		return
	}

	writeSuccess(w, http.StatusCreated, post, nil)
}

// UpdatePost updates an existing post (admin only)
func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	if !utils.EnsureMethod(w, r, http.MethodPut) {
		return
	}

	id, err := postIDFromPath(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Get existing post
	post, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		log.Printf("Error getting post: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to fetch post")
		return
	}

	// Parse update input
	var input models.UpdatePostInput
	if err := utils.DecodeJSONBody(w, r, &input, maxBodyBytes); err != nil {
		log.Printf("Invalid update post payload: %v", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Apply updates
	if input.Slug != nil {
		post.Slug = *input.Slug
	}
	if input.Title != nil {
		post.Title = *input.Title
	}
	if input.Excerpt != nil {
		post.Excerpt = input.Excerpt
	}
	if input.Date != nil {
		if err := models.ValidateDate(*input.Date); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid date format")
			return
		}
		post.Date = *input.Date
	}
	if input.Tags != nil {
		post.Tags = input.Tags
	}
	if input.Content != nil {
		post.Content = *input.Content
	}

	if err := h.repo.Update(r.Context(), post); err != nil {
		if errors.Is(err, repository.ErrPostAlreadyExists) {
			writeError(w, http.StatusConflict, "Post with this slug already exists")
			return
		}
		log.Printf("Error updating post: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to update post")
		return
	}

	writeSuccess(w, http.StatusOK, post, nil)
}

// DeletePost deletes a post (admin only)
func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	if !utils.EnsureMethod(w, r, http.MethodDelete) {
		return
	}

	id, err := postIDFromPath(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeError(w, http.StatusNotFound, "Post not found")
			return
		}
		log.Printf("Error deleting post: %v", err)
		writeError(w, http.StatusInternalServerError, "Failed to delete post")
		return
	}

	writeSuccess(w, http.StatusOK, map[string]string{"message": "Post deleted"}, nil)
}

func slugFromPath(path string) (string, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 || parts[2] == "" {
		return "", fmt.Errorf("invalid slug in URL")
	}
	return parts[2], nil
}

func postIDFromPath(path string) (int64, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 || parts[3] == "" {
		return 0, fmt.Errorf("invalid post ID in URL")
	}

	id, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid post ID")
	}
	return id, nil
}

func responseMeta(limit, offset int, total interface{}) map[string]interface{} {
	meta := map[string]interface{}{
		"limit":  limit,
		"offset": offset,
	}

	if total != nil {
		meta["total"] = total
	}

	return meta
}

func writeSuccess(w http.ResponseWriter, status int, data interface{}, meta interface{}) {
	if err := utils.RespondSuccess(w, status, data, meta); err != nil {
		log.Printf("Error writing success response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	if err := utils.RespondError(w, status, message); err != nil {
		log.Printf("Error writing error response: %v", err)
	}
}
