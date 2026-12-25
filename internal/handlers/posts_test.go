package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abuamar142/portfolio-service/internal/middleware"
	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/google/uuid"
)

func TestPostOwnerOnly(t *testing.T) {
	owner := uuid.New()
	tests := map[string]struct {
		ownerID string
		user    *models.AuthUser
		want    int
	}{
		"owner":               {owner.String(), &models.AuthUser{ID: owner}, http.StatusOK},
		"another account":     {owner.String(), &models.AuthUser{ID: uuid.New()}, http.StatusForbidden},
		"no user":             {owner.String(), nil, http.StatusForbidden},
		"owner id is not set": {"", &models.AuthUser{ID: owner}, http.StatusForbidden},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/posts", nil)
			if tt.user != nil {
				r = r.WithContext(context.WithValue(r.Context(), middleware.UserKey, tt.user))
			}
			w := httptest.NewRecorder()
			ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
			NewPostHandler(nil, tt.ownerID).OwnerOnly(ok).ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestValidatePost(t *testing.T) {
	valid := models.PostInput{Slug: "halo-dunia-2", Title: "Halo", Body: "isi", Date: "2026-12-25"}
	if msg := validatePost(valid); msg != "" {
		t.Fatalf("valid post refused: %s", msg)
	}
	tests := map[string]func(*models.PostInput){
		"no title":        func(p *models.PostInput) { p.Title = "" },
		"blank body":      func(p *models.PostInput) { p.Body = " \n" },
		"path in slug":    func(p *models.PostInput) { p.Slug = "../x" },
		"uppercase slug":  func(p *models.PostInput) { p.Slug = "Halo" },
		"trailing dash":   func(p *models.PostInput) { p.Slug = "halo-" },
		"list page slug":  func(p *models.PostInput) { p.Slug = "index" },
		"long slug":       func(p *models.PostInput) { p.Slug = strings.Repeat("a", 101) },
		"impossible date": func(p *models.PostInput) { p.Date = "2026-02-30" },
		"empty tag":       func(p *models.PostInput) { p.Tags = []string{""} },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			post := valid
			change(&post)
			if validatePost(post) == "" {
				t.Fatal("accepted")
			}
		})
	}
}
