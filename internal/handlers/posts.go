package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/abuamar142/portfolio-service/internal/middleware"
	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/abuamar142/portfolio-service/internal/response"
	"github.com/abuamar142/portfolio-service/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type postStore interface {
	Public(ctx context.Context, kind, today string, page models.PostPage) ([]models.Post, error)
	All(ctx context.Context) ([]models.PostWithVotes, error)
	Create(ctx context.Context, in models.PostInput) (models.Post, error)
	Update(ctx context.Context, id uuid.UUID, in models.PostInput) (models.Post, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type imageStore interface {
	Upload(ctx context.Context, token, resource, id, field string, body []byte) (publicURL, key string, err error)
}

type PostHandler struct {
	store   postStore
	images  imageStore
	ownerID string
}

func NewPostHandler(store postStore, images imageStore, ownerID string) *PostHandler {
	return &PostHandler{store: store, images: images, ownerID: ownerID}
}

// OwnerOnly guards every route but the public list. The site renders a post's
// Markdown as HTML, so nobody else may write one.
func (h *PostHandler) OwnerOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := middleware.GetUser(r.Context())
		if user == nil || h.ownerID == "" || user.ID.String() != h.ownerID {
			response.Error(w, http.StatusForbidden, "OWNER_ONLY", "only the owner can manage posts", "")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// maxPostBytes is far above a long article.
const maxPostBytes = 512 * 1024

var postSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validatePost(in models.PostInput) string {
	switch {
	case in.Title == "":
		return "title is required"
	case utf8.RuneCountInString(in.Title) > 200:
		return "title must be at most 200 characters"
	case !postSlug.MatchString(in.Slug) || len(in.Slug) > 100:
		return "slug must be at most 100 lowercase letters, digits and single dashes"
	case in.Slug == "index":
		// The site serves blogs/index.html as the list.
		return "slug must not be index"
	case utf8.RuneCountInString(in.Excerpt) > 500:
		return "excerpt must be at most 500 characters"
	case strings.TrimSpace(in.Body) == "":
		return "body is required"
	case len(in.Tags) > 10:
		return "at most 10 tags are allowed"
	}
	for _, tag := range in.Tags {
		if tag == "" || utf8.RuneCountInString(tag) > 50 {
			return "each tag must have 1 to 50 characters"
		}
	}
	if _, err := time.Parse(time.DateOnly, in.Date); err != nil {
		return "date must be YYYY-MM-DD"
	}
	if en := in.EN; en != nil && *en != (models.PostText{}) {
		switch {
		case en.Title == "" || strings.TrimSpace(en.Body) == "":
			return "the English version needs a title and a body"
		case utf8.RuneCountInString(en.Title) > 200 || utf8.RuneCountInString(en.Excerpt) > 500:
			return "the English title or excerpt is too long"
		}
	}
	return ""
}

func readPost(w http.ResponseWriter, r *http.Request) (models.PostInput, bool) {
	var in models.PostInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPostBytes)).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "invalid or too large request body", "")
		return in, false
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Excerpt = strings.TrimSpace(in.Excerpt)
	if in.EN != nil {
		in.EN.Title = strings.TrimSpace(in.EN.Title)
		in.EN.Excerpt = strings.TrimSpace(in.EN.Excerpt)
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}
	if msg := validatePost(in); msg != "" {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", msg, "")
		return in, false
	}
	return in, true
}

func postID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "invalid post ID", "")
	}
	return id, err == nil
}

func postError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		response.Error(w, http.StatusNotFound, "NOT_FOUND", "post not found", "")
	case errors.Is(err, services.ErrSlugTaken):
		response.Error(w, http.StatusConflict, "SLUG_TAKEN", err.Error(), "")
	default:
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "post request failed", err.Error())
	}
}

// List godoc
// @Summary      List blog posts
// @Description  Published posts whose date has come, newest first, with their Markdown
// @Tags         posts
// @Produce      json
// @Success      200 {array} models.Post
// @Router       /posts [get]
func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, models.PostArticle, models.PostPage{})
}

const maxNewsLimit = 100

// ListNews godoc
// @Summary      List daily news digests
// @Description  Published digests, newest first, with their Markdown. All of them without a limit.
// @Tags         posts
// @Produce      json
// @Param        before query string false "Only digests older than this day (YYYY-MM-DD)"
// @Param        limit  query int    false "At most this many, 1 to 100"
// @Success      200 {array} models.Post
// @Failure      400 {object} response.Response
// @Router       /news [get]
func (h *PostHandler) ListNews(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page := models.PostPage{Before: query.Get("before")}
	if page.Before != "" {
		if _, err := time.Parse(time.DateOnly, page.Before); err != nil {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "before must be YYYY-MM-DD", "")
			return
		}
	}
	if limit := query.Get("limit"); limit != "" {
		n, err := strconv.Atoi(limit)
		if err != nil || n < 1 || n > maxNewsLimit {
			response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be 1 to 100", "")
			return
		}
		page.Limit = n
	}
	h.list(w, r, models.PostNews, page)
}

func (h *PostHandler) list(w http.ResponseWriter, r *http.Request, kind string, page models.PostPage) {
	posts, err := h.store.Public(r.Context(), kind, visitDay(time.Now()), page)
	if err != nil {
		postError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "posts retrieved", posts)
}

// ListAll godoc
// @Summary      List blog posts and digests with drafts and scheduled ones (owner only)
// @Tags         posts
// @Produce      json
// @Success      200 {array} models.PostWithVotes
// @Router       /posts/all [get]
func (h *PostHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	posts, err := h.store.All(r.Context())
	if err != nil {
		postError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "posts retrieved", posts)
}

// Create godoc
// @Summary      Create a blog post (owner only)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        body body models.PostInput true "Post"
// @Success      201 {object} models.Post
// @Failure      409 {object} response.Response
// @Router       /posts [post]
func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	in, ok := readPost(w, r)
	if !ok {
		return
	}
	post, err := h.store.Create(r.Context(), in)
	if err != nil {
		postError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, "post created", post)
}

// Update godoc
// @Summary      Update a blog post (owner only)
// @Tags         posts
// @Accept       json
// @Produce      json
// @Param        id path string true "Post ID"
// @Param        body body models.PostInput true "Post"
// @Success      200 {object} models.Post
// @Failure      409 {object} response.Response
// @Router       /posts/{id} [put]
func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := postID(w, r)
	if !ok {
		return
	}
	in, ok := readPost(w, r)
	if !ok {
		return
	}
	post, err := h.store.Update(r.Context(), id, in)
	if err != nil {
		postError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "post updated", post)
}

// maxImageBytes leaves room above what the editor sends: it shrinks images to
// under 1 MB first.
const maxImageBytes = 5 << 20

// UploadImage godoc
// @Summary      Upload an image for a blog post (owner only)
// @Description  Raw PNG, JPEG or WebP bytes. Not tied to a post, which may not be saved yet.
// @Tags         posts
// @Accept       image/png,image/jpeg,image/webp
// @Produce      json
// @Success      201 {object} map[string]string "url"
// @Failure      413 {object} response.Response
// @Failure      415 {object} response.Response
// @Failure      503 {object} response.Response
// @Router       /posts/images [post]
func (h *PostHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageBytes))
	if err != nil {
		response.Error(w, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "image must be 5 MB or smaller", "")
		return
	}
	// The bytes decide, not the header; media-service also takes PDF and SVG.
	switch http.DetectContentType(body) {
	case "image/png", "image/jpeg", "image/webp":
	default:
		response.Error(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_TYPE", "image must be PNG, JPEG or WebP", "")
		return
	}
	url, _, err := h.images.Upload(r.Context(), bearerToken(r), "posts", uuid.NewString(), "image", body)
	if err != nil {
		writeFileError(w, "upload", err)
		return
	}
	response.JSON(w, http.StatusCreated, "image uploaded", map[string]string{"url": url})
}

// Delete godoc
// @Summary      Delete a blog post (owner only)
// @Tags         posts
// @Produce      json
// @Param        id path string true "Post ID"
// @Success      200 {object} response.Response
// @Router       /posts/{id} [delete]
func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := postID(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		postError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, "post deleted", nil)
}
