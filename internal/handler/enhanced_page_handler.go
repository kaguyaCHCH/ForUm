package handler

import (
	"encoding/json"
	"forum1/internal/entity"
	"forum1/internal/service"
	"forum1/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// EnhancedPageHandler extends PageHandler with JSON template support
type EnhancedPageHandler struct {
	*PageHandler
}

func NewEnhancedPageHandler(p service.PostService, b service.BoardService) *EnhancedPageHandler {
	return &EnhancedPageHandler{
		PageHandler: NewPageHandler(p, b),
	}
}

// WithComments allows injecting CommentService fluently after construction
func (h *EnhancedPageHandler) WithComments(c service.CommentService) *EnhancedPageHandler {
	h.PageHandler = h.PageHandler.WithComments(c)
	return h
}

// HomePageJSON returns home page data as JSON
func (h *EnhancedPageHandler) HomePageJSON(w http.ResponseWriter, r *http.Request) {
	// Load boards for sidebar/home
	boards, _ := h.boards.List(r.Context())
	posts, _ := h.posts.GetAllPosts(r.Context())

	data := map[string]interface{}{
		"Boards": boards,
		"Posts":  posts,
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("home_page", data)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// BoardsListPageJSON returns boards list as JSON
func (h *EnhancedPageHandler) BoardsListPageJSON(w http.ResponseWriter, r *http.Request) {
	boards, _ := h.boards.List(r.Context())
	query := r.URL.Query().Get("q")

	data := map[string]interface{}{
		"Boards": boards,
		"Query":  query,
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("boards_list_page", data)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// BoardPageJSON returns board page data as JSON
func (h *EnhancedPageHandler) BoardPageJSON(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	slug := vars["slug"]
	b, err := h.boards.GetBySlug(r.Context(), slug)
	if err != nil {
		http.Error(w, "Board not found", http.StatusNotFound)
		return
	}
	posts, _ := h.posts.GetPostsByBoard(r.Context(), int64(b.ID))

	data := map[string]interface{}{
		"Board": b,
		"Posts": posts,
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("board_page", data)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// PostPageJSON returns post page data as JSON
func (h *EnhancedPageHandler) PostPageJSON(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, _ := strconv.ParseInt(idStr, 10, 64)
	post, _ := h.posts.GetPostByID(r.Context(), id)

	// Load comments with like/dislike counters
	var comments []entity.Comment
	if h.comments != nil {
		cs, _ := h.comments.GetCommentsByPost(r.Context(), id)
		comments = cs
	}

	if post != nil {
		post.Comments = comments
		// Load like/dislike counters for the post via service
		if likes, dislikes, err := h.posts.GetPostVotes(r.Context(), id); err == nil {
			post.Likes, post.Dislikes = likes, dislikes
		}
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("post_page", post)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

// ProfilePageJSON returns profile page data as JSON
func (h *EnhancedPageHandler) ProfilePageJSON(w http.ResponseWriter, r *http.Request) {
	// Get user from cookie or session
	userCookie, err := r.Cookie("user")
	var userData map[string]interface{}

	if err == nil && userCookie != nil {
		userData = map[string]interface{}{
			"Username": userCookie.Value,
			"Email":    "user@example.com", // This should come from user service
		}
	} else {
		userData = map[string]interface{}{
			"Username": "",
			"Email":    "",
		}
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("profile_page", userData)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userData)
}

// CreatePostPageJSON returns create post page data as JSON
func (h *EnhancedPageHandler) CreatePostPageJSON(w http.ResponseWriter, r *http.Request) {
	boards, _ := h.boards.List(r.Context())

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("create_post_page", boards)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(boards)
}

// SearchPageJSON returns search results as JSON
func (h *EnhancedPageHandler) SearchPageJSON(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	// Search boards
	boards, _ := h.boards.List(r.Context())
	var boardsResult []interface{}
	for _, board := range boards {
		if query == "" || contains(board.Title, query) || contains(board.Description, query) {
			boardsResult = append(boardsResult, board)
		}
	}

	// Search posts
	posts, _ := h.posts.GetAllPosts(r.Context())
	var postsResult []interface{}
	for _, post := range posts {
		if query == "" || contains(post.Title, query) || contains(post.Content, query) {
			postsResult = append(postsResult, post)
		}
	}

	data := map[string]interface{}{
		"Query":        query,
		"Boards":       boardsResult,
		"Posts":        postsResult,
		"BoardsResult": boardsResult,
		"PostsResult":  postsResult,
	}

	// Check if client wants JSON template
	if r.URL.Query().Get("template") == "json" {
		template, err := utils.RenderJSONTemplate("search_page", data)
		if err != nil {
			http.Error(w, "Template rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(template)
		return
	}

	// Return raw data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// Helper function for string contains
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				contains(s[1:], substr))))
}
