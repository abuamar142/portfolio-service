package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type fakeVotes map[string]int

func (f fakeVotes) Vote(_ context.Context, slug string, helpful bool, _ string) error {
	if helpful {
		f[slug]++
	} else {
		f[slug]--
	}
	return nil
}

func TestVotes(t *testing.T) {
	votes := fakeVotes{}
	router := chi.NewRouter()
	router.Post("/posts/{slug}/votes", NewVoteHandler(votes, []string{"https://site"}).Create)
	vote := func(slug, body, origin, agent, ip string) int {
		r := httptest.NewRequest(http.MethodPost, "/posts/"+slug+"/votes", strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("User-Agent", agent)
		r.Header.Set("CF-Connecting-IP", ip)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}

	const yes, no = `{"helpful":true}`, `{"helpful":false}`
	vote("a", yes, "https://site", browser, "1.1.1.1")
	vote("a", yes, "https://site", browser, "1.1.1.1") // again
	vote("a", yes, "https://site", browser, "2.2.2.2")
	vote("b", no, "https://site", browser, "1.1.1.1") // another post
	vote("a", yes, "https://elsewhere", browser, "3.3.3.3")
	vote("a", yes, "https://site", "Googlebot/2.1", "4.4.4.4")
	if votes["a"] != 2 || votes["b"] != -1 {
		t.Fatalf("votes = %v, want a:2 b:-1", votes)
	}

	for _, body := range []string{`{`, `{}`, `{"helpful":"yes"}`} {
		if code := vote("a", body, "https://site", browser, "5.5.5.5"); code != http.StatusBadRequest {
			t.Errorf("%s: status %d", body, code)
		}
	}
	if code := vote("A..b", yes, "https://site", browser, "5.5.5.5"); code != http.StatusBadRequest {
		t.Errorf("invalid slug: status %d", code)
	}
}
