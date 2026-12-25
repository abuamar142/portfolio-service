package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/abuamar142/portfolio-service/internal/middleware"
	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/abuamar142/portfolio-service/internal/response"
	"github.com/go-chi/chi/v5"
)

type voteStore interface {
	Vote(ctx context.Context, slug string, helpful bool, today string) error
}

// VoteHandler counts whether a post helped, without storing who said so.
type VoteHandler struct {
	store   voteStore
	origins siteOrigins
	seen    *dailyVisitors
}

func NewVoteHandler(store voteStore, allowedOrigins []string) *VoteHandler {
	return &VoteHandler{store: store, origins: newSiteOrigins(allowedOrigins), seen: &dailyVisitors{}}
}

// Create godoc
// @Summary      Say whether a blog post helped
// @Description  Public. One vote per post, visitor and day counts; only totals are stored.
// @Tags         posts
// @Accept       json
// @Param        slug path string true "Post slug"
// @Param        body body models.PostVoteRequest true "Vote"
// @Success      204
// @Failure      400 {object} response.Response
// @Router       /posts/{slug}/votes [post]
func (h *VoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var req models.PostVoteRequest
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req)
	if err != nil || req.Helpful == nil || len(slug) > 100 || !postSlug.MatchString(slug) {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid vote", "")
		return
	}
	day := visitDay(time.Now())
	if h.origins.visitor(r) && h.seen.isNew(day, slug+"\x00"+middleware.ClientIP(r)+"\x00"+r.UserAgent()) {
		if err := h.store.Vote(r.Context(), slug, *req.Helpful, day); err != nil {
			log.Printf("votes: %v", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}
