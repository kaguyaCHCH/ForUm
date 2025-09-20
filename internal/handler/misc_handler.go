package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"forum1/db"
	"forum1/internal/entity"
	"forum1/internal/models"
	"forum1/internal/service"
	"forum1/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	_ "forum1/docs" // Swagger docs
)

type PageHandler struct {
	posts    service.PostService
	boards   service.BoardService
	comments service.CommentService
}

// WithComments allows injecting CommentService fluently after construction
func (h *PageHandler) WithComments(c service.CommentService) *PageHandler {
	h.comments = c
	return h
}

func NewPageHandler(p service.PostService, b service.BoardService) *PageHandler {
	// Backwards-compatible constructor; comments can be injected later if needed
	return &PageHandler{posts: p, boards: b}
}

// HomePageHTML возвращает главную страницу форума
// @Summary Главная страница
// @Description Возвращает HTML главной страницы форума с постами и досками
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Success 200 {string} string "HTML страница"
// @Router / [get]
func (h *PageHandler) HomePageHTML(w http.ResponseWriter, r *http.Request) {
	// Load boards for sidebar/home
	boards, _ := h.boards.List(r.Context())
	posts, _ := h.posts.GetAllPosts(r.Context())

	data := map[string]interface{}{
		"Boards": boards,
		"Posts":  posts,
	}
	utils.RenderTemplate(w, "home_page.html", data)
}

// BoardsListPage возвращает страницу со списком досок
// @Summary Список досок
// @Description Возвращает HTML страницу со списком всех досок форума
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Success 200 {string} string "HTML страница"
// @Router /boards [get]
func (h *PageHandler) BoardsListPage(w http.ResponseWriter, r *http.Request) {
	boards, _ := h.boards.List(r.Context())
	query := r.URL.Query().Get("q")

	data := map[string]interface{}{
		"Boards": boards,
		"Query":  query,
	}
	utils.RenderTemplate(w, "boards_list_page.html", data)
}

// BoardPage возвращает страницу конкретной доски
// @Summary Страница доски
// @Description Возвращает HTML страницу конкретной доски с постами
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Param slug path string true "Slug доски"
// @Success 200 {string} string "HTML страница"
// @Failure 404 {string} string "Доска не найдена"
// @Router /board/{slug} [get]
func (h *PageHandler) BoardPage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	slug := vars["slug"]
	b, err := h.boards.GetBySlug(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	posts, _ := h.posts.GetPostsByBoard(r.Context(), int64(b.ID))
	data := map[string]interface{}{"Board": b, "Posts": posts}
	utils.RenderTemplate(w, "board_page.html", data)
}

// PostPageHTML возвращает страницу конкретного поста
// @Summary Страница поста
// @Description Возвращает HTML страницу конкретного поста с комментариями
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Param id path string true "ID поста"
// @Success 200 {string} string "HTML страница"
// @Failure 404 {string} string "Пост не найден"
// @Router /post/{id} [get]
func (h *PageHandler) PostPageHTML(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, _ := strconv.ParseInt(idStr, 10, 64)
	post, _ := h.posts.GetPostByID(r.Context(), id)

	// Load comments with like/dislike counters
	var comments []entity.Comment
	if h.comments != nil {
		cs, _ := h.comments.GetCommentsByPost(r.Context(), id)
		comments = cs
	} else {
		// fallback to models
		comments, _ = models.GetCommentsByPost(int(id))
	}
	if post != nil {
		post.Comments = comments
		// Load like/dislike counters for the post via service
		if likes, dislikes, err := h.posts.GetPostVotes(r.Context(), id); err == nil {
			post.Likes, post.Dislikes = likes, dislikes
		}
	}

	// Pass the post as root context as expected by the template
	utils.RenderTemplate(w, "post_page.html", post)
}

func (h *PageHandler) ProfilePageHTML(w http.ResponseWriter, r *http.Request) {
	// Get user from cookie
	userCookie, err := r.Cookie("user")
	var userData map[string]interface{}

	if err == nil && userCookie != nil {
		var userID int
		var email string
		err := db.DB.QueryRow("SELECT id, email FROM users WHERE username=$1", userCookie.Value).Scan(&userID, &email)
		if err == nil {
			userData = map[string]interface{}{
				"Username": userCookie.Value,
				"Email":    email,
			}
		}
	}

	utils.RenderTemplate(w, "profile_page.html", userData)
}

// LoginPage godoc
// @Summary User login
// @Tags Auth
// @Accept application/x-www-form-urlencoded
// @Param username formData string true "Username"
// @Param password formData string true "Password"
// @Success 302 {string} string "redirect to profile"
// @Failure 401 {object} map[string]string
// @Router /api/login [post]
func (h *PageHandler) LoginPageHTML(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate(w, "login_page.html", map[string]interface{}{})
}

// RegisterPage godoc
// @Summary Register page
// @Description Возвращает HTML страницу регистрации
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Success 200 {string} string "HTML страница регистрации"
// @Router /register [get]
func (h *PageHandler) RegisterPageHTML(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate(w, "register_page.html", map[string]interface{}{})
}

// CreatePostPageHTML godoc
// @Summary Create post page
// @Description Возвращает HTML страницу создания поста
// @Tags HTML Pages
// @Accept html
// @Produce html
// @Success 200 {string} string "HTML страница создания поста"
// @Router /create-post [get]
func (h *PageHandler) CreatePostPageHTML(w http.ResponseWriter, r *http.Request) {
	boards, _ := h.boards.List(r.Context())
	// Template expects to range over root (.)
	utils.RenderTemplate(w, "create_post_page.html", boards)
}

func (h *PageHandler) BoardsSearchPageHTML(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	data := map[string]interface{}{
		"Query": query,
	}
	utils.RenderTemplate(w, "boards_search_page.html", data)
}

func (h *PageHandler) SearchPageHTML(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	// Search boards
	boards, _ := h.boards.List(r.Context())
	var boardsResult []interface{}
	for _, board := range boards {
		if query == "" || containsString(board.Title, query) || containsString(board.Description, query) {
			boardsResult = append(boardsResult, board)
		}
	}

	// Search posts
	posts, _ := h.posts.GetAllPosts(r.Context())
	var postsResult []interface{}
	for _, post := range posts {
		if query == "" || containsString(post.Title, query) || containsString(post.Content, query) {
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

	utils.RenderTemplate(w, "search_page.html", data)
}

func (h *PageHandler) SettingsPageHTML(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate(w, "settings_page.html", map[string]interface{}{})
}

func (h *PageHandler) MessagesPageHTML(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate(w, "messages_page.html", map[string]interface{}{})
}

func (h *PageHandler) NotificationsPageHTML(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate(w, "notifications_page.html", map[string]interface{}{})
}

// HomePageJSON возвращает данные главной страницы в JSON формате
// @Summary Данные главной страницы
// @Description Возвращает JSON данные для главной страницы с постами и досками
// @Tags JSON API
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Данные главной страницы"
// @Router /api/home [get]
func (h *PageHandler) HomePageJSON(w http.ResponseWriter, r *http.Request) {
	boards, err := h.boards.List(r.Context())
	if err != nil {
		http.Error(w, "Failed to load boards: "+err.Error(), http.StatusInternalServerError)
		return
	}

	posts, err := h.posts.GetAllPosts(r.Context())
	if err != nil {
		http.Error(w, "Failed to load posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"boards": boards,
		"posts":  posts,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// BoardsListPageJSON возвращает список досок в JSON формате
// @Summary Список досок JSON
// @Description Возвращает JSON список всех досок форума
// @Tags JSON API
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Список досок"
// @Router /api/boards [get]
func (h *PageHandler) BoardsListPageJSON(w http.ResponseWriter, r *http.Request) {
	boards, err := h.boards.List(r.Context())
	if err != nil {
		http.Error(w, "Failed to load boards: "+err.Error(), http.StatusInternalServerError)
		return
	}

	query := r.URL.Query().Get("q")

	data := map[string]interface{}{
		"boards": boards,
		"query":  query,
		"count":  len(boards),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// BoardPageJSON возвращает данные доски в JSON формате
// @Summary Данные доски JSON
// @Description Возвращает JSON данные конкретной доски с постами
// @Tags JSON API
// @Accept json
// @Produce json
// @Param slug path string true "Slug доски"
// @Success 200 {object} map[string]interface{} "Данные доски"
// @Failure 404 {string} string "Доска не найдена"
// @Router /api/board/{slug} [get]
func (h *PageHandler) BoardPageJSON(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	slug := vars["slug"]

	b, err := h.boards.GetBySlug(r.Context(), slug)
	if err != nil {
		http.Error(w, "Board not found: "+err.Error(), http.StatusNotFound)
		return
	}

	posts, err := h.posts.GetPostsByBoard(r.Context(), int64(b.ID))
	if err != nil {
		http.Error(w, "Failed to load posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"board": b,
		"posts": posts,
		"count": len(posts),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// PostPageJSON возвращает данные поста в JSON формате
// @Summary Данные поста JSON
// @Description Возвращает JSON данные конкретного поста с комментариями
// @Tags JSON API
// @Accept json
// @Produce json
// @Param id path string true "ID поста"
// @Success 200 {object} map[string]interface{} "Данные поста"
// @Failure 404 {string} string "Пост не найден"
// @Router /api/post/{id} [get]
func (h *PageHandler) PostPageJSON(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.posts.GetPostByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Post not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Load comments
	var comments []entity.Comment
	if h.comments != nil {
		cs, err := h.comments.GetCommentsByPost(r.Context(), id)
		if err != nil {
			http.Error(w, "Failed to load comments: "+err.Error(), http.StatusInternalServerError)
			return
		}
		comments = cs
	} else {
		comments, err = models.GetCommentsByPost(int(id))
		if err != nil {
			http.Error(w, "Failed to load comments: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	post.Comments = comments

	// Load like/dislike counters
	if likes, dislikes, err := h.posts.GetPostVotes(r.Context(), id); err == nil {
		post.Likes, post.Dislikes = likes, dislikes
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

// Serve post image as /post/{id}/image
func (h *PageHandler) PostImage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	p, err := models.GetPostByID(id)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(p.ImageData) == 0 {
		http.NotFound(w, r)
		return
	}
	ct := http.DetectContentType(p.ImageData)
	w.Header().Set("Content-Type", ct)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(p.ImageData)
}

// Like/Dislike post via GET links
// LikePost ставит лайк посту
// @Summary Лайк поста
// @Description Ставит лайк посту и перенаправляет обратно
// @Tags Posts
// @Accept html
// @Produce html
// @Param id path string true "ID поста"
// @Success 302 {string} string "Перенаправление"
// @Failure 404 {string} string "Пост не найден"
// @Router /post/{id}/like [get]
func (h *PageHandler) LikePost(w http.ResponseWriter, r *http.Request) {
	h.votePost(w, r, 1)
}

// DislikePost ставит дизлайк посту
// @Summary Дизлайк поста
// @Description Ставит дизлайк посту и перенаправляет обратно
// @Tags Posts
// @Accept html
// @Produce html
// @Param id path string true "ID поста"
// @Success 302 {string} string "Перенаправление"
// @Failure 404 {string} string "Пост не найден"
// @Router /post/{id}/dislike [get]
func (h *PageHandler) DislikePost(w http.ResponseWriter, r *http.Request) {
	h.votePost(w, r, -1)
}

// Like/Dislike comment via GET links (?post_id= for redirect)
// LikeComment ставит лайк комментарию
// @Summary Лайк комментария
// @Description Ставит лайк комментарию и перенаправляет обратно
// @Tags Comments
// @Accept html
// @Produce html
// @Param id path string true "ID комментария"
// @Success 302 {string} string "Перенаправление"
// @Failure 404 {string} string "Комментарий не найден"
// @Router /comment/{id}/like [get]
func (h *PageHandler) LikeComment(w http.ResponseWriter, r *http.Request) {
	h.voteComment(w, r, 1)
}

// DislikeComment ставит дизлайк комментарию
// @Summary Дизлайк комментария
// @Description Ставит дизлайк комментарию и перенаправляет обратно
// @Tags Comments
// @Accept html
// @Produce html
// @Param id path string true "ID комментария"
// @Success 302 {string} string "Перенаправление"
// @Failure 404 {string} string "Комментарий не найден"
// @Router /comment/{id}/dislike [get]
func (h *PageHandler) DislikeComment(w http.ResponseWriter, r *http.Request) {
	h.voteComment(w, r, -1)
}

// Helpers
func (h *PageHandler) votePost(w http.ResponseWriter, r *http.Request, value int) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	cookie, err := r.Cookie("user")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	var userID int
	if err := db.DB.QueryRow("SELECT id FROM users WHERE username=$1", cookie.Value).Scan(&userID); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	postID, _ := strconv.Atoi(idStr)
	if err := h.posts.SetPostVote(r.Context(), int64(postID), int64(userID), value); err != nil {
		http.Error(w, "vote error", http.StatusInternalServerError)
		return
	}
	// If client expects JSON (AJAX), return new counters
	if acceptsJSON(r) {
		likes, dislikes, _ := h.posts.GetPostVotes(r.Context(), int64(postID))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"likes":%d,"dislikes":%d}`, likes, dislikes)))
		return
	}
	http.Redirect(w, r, "/post/"+idStr, http.StatusSeeOther)
}

func (h *PageHandler) voteComment(w http.ResponseWriter, r *http.Request, value int) {
	vars := mux.Vars(r)
	commentIDStr := vars["id"]
	postID := r.URL.Query().Get("post_id")
	cookie, err := r.Cookie("user")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	var userID int
	if err := db.DB.QueryRow("SELECT id FROM users WHERE username=$1", cookie.Value).Scan(&userID); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	cid, _ := strconv.Atoi(commentIDStr)
	if h.comments != nil {
		if err := h.comments.SetCommentVote(r.Context(), int64(cid), int64(userID), value); err != nil {
			http.Error(w, "vote error", http.StatusInternalServerError)
			return
		}
	} else if _, err := db.DB.Exec(`INSERT INTO comment_votes (comment_id, user_id, value) VALUES ($1,$2,$3)
        ON CONFLICT (comment_id,user_id) DO UPDATE SET value=EXCLUDED.value`, cid, userID, value); err != nil {
		http.Error(w, "vote error", http.StatusInternalServerError)
		return
	}
	if acceptsJSON(r) {
		var likes, dislikes int
		if h.comments != nil {
			likes, dislikes, _ = h.comments.GetCommentVotes(r.Context(), int64(cid))
		} else {
			_ = db.DB.QueryRow(`SELECT COALESCE(SUM(CASE WHEN value=1 THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN value=-1 THEN 1 ELSE 0 END),0) FROM comment_votes WHERE comment_id=$1`, cid).Scan(&likes, &dislikes)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"likes":%d,"dislikes":%d}`, likes, dislikes)))
		return
	}
	if postID == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

// acceptsJSON returns true if request Accept header prefers JSON
func acceptsJSON(r *http.Request) bool {
	a := r.Header.Get("Accept")
	if a == "" {
		return false
	}
	return strings.Contains(a, "application/json")
}

// Helper function for string contains (case-insensitive)
func containsString(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
