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
			NewPostHandler(nil, nil, tt.ownerID).OwnerOnly(ok).ServeHTTP(w, r)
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
	valid.EN = &models.PostText{}
	if msg := validatePost(valid); msg != "" {
		t.Fatalf("empty English version refused: %s", msg)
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
		"half in English": func(p *models.PostInput) { p.EN = &models.PostText{Title: "Hello"} },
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

type fakePosts struct {
	postStore
	page *models.PostPage
}

func (f *fakePosts) Public(_ context.Context, _, _ string, page models.PostPage) ([]models.Post, error) {
	f.page = &page
	return []models.Post{}, nil
}

func TestListNewsPage(t *testing.T) {
	tests := map[string]struct {
		query string
		want  *models.PostPage // nil: refused
	}{
		"everything":      {"", &models.PostPage{}},
		"latest":          {"?limit=8", &models.PostPage{Limit: 8}},
		"older":           {"?before=2026-12-21&limit=7", &models.PostPage{Before: "2026-12-21", Limit: 7}},
		"impossible date": {"?before=2026-13-01", nil},
		"zero":            {"?limit=0", nil},
		"too many":        {"?limit=101", nil},
		"not a number":    {"?limit=x", nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			store := &fakePosts{}
			w := httptest.NewRecorder()
			NewPostHandler(store, nil, "").ListNews(w, httptest.NewRequest(http.MethodGet, "/api/v1/news"+tt.query, nil))
			if tt.want == nil {
				if w.Code != http.StatusBadRequest || store.page != nil {
					t.Fatalf("status = %d, asked the store for %+v", w.Code, store.page)
				}
				return
			}
			if w.Code != http.StatusOK || store.page == nil || *store.page != *tt.want {
				t.Fatalf("status = %d, page = %+v, want %+v", w.Code, store.page, *tt.want)
			}
		})
	}
}

type fakeImages struct{ resource, token string }

func (f *fakeImages) Upload(_ context.Context, token, resource, _, _ string, _ []byte) (string, string, error) {
	f.token, f.resource = token, resource
	return "https://files.example/posts/x.png", "posts/x.png", nil
}

func TestPostUploadImage(t *testing.T) {
	png := "\x89PNG\r\n\x1a\n" + strings.Repeat("\x00", 32)
	tests := map[string]struct {
		body string
		want int
	}{
		"png":                    {png, http.StatusCreated},
		"script called an image": {"<svg onload=alert(1)>", http.StatusUnsupportedMediaType},
		"pdf":                    {"%PDF-1.7", http.StatusUnsupportedMediaType},
		"empty":                  {"", http.StatusUnsupportedMediaType},
		"too large":              {png + strings.Repeat("x", maxImageBytes), http.StatusRequestEntityTooLarge},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			images := &fakeImages{}
			r := httptest.NewRequest(http.MethodPost, "/api/v1/posts/images", strings.NewReader(tt.body))
			r.Header.Set("Authorization", "Bearer the-token")
			r.Header.Set("Content-Type", "image/png")
			w := httptest.NewRecorder()
			NewPostHandler(nil, images, "").UploadImage(w, r)
			if w.Code != tt.want {
				t.Fatalf("status = %d, want %d", w.Code, tt.want)
			}
			if stored := images.resource != ""; stored != (tt.want == http.StatusCreated) {
				t.Fatalf("stored = %v", stored)
			}
			if tt.want == http.StatusCreated && (images.token != "the-token" || !strings.Contains(w.Body.String(), "files.example")) {
				t.Fatalf("token %q, body %s", images.token, w.Body)
			}
		})
	}
}
