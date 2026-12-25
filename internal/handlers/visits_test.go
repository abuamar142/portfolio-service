package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abuamar142/portfolio-service/internal/models"
)

type fakeVisits struct {
	recorded []models.RecordVisitRequest
	visitors int
}

func (f *fakeVisits) Record(_ context.Context, _ string, req models.RecordVisitRequest, newVisitor bool) error {
	f.recorded = append(f.recorded, req)
	if newVisitor {
		f.visitors++
	}
	return nil
}

func (f *fakeVisits) Stats(context.Context, string) (*models.VisitStats, error) { return nil, nil }

const browser = "Mozilla/5.0 (X11; Linux x86_64) Chrome/150.0.0.0"

func visit(h *VisitHandler, body, origin, agent, ip string) int {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/visits", strings.NewReader(body))
	r.Header.Set("Origin", origin)
	r.Header.Set("User-Agent", agent)
	r.Header.Set("CF-Connecting-IP", ip)
	w := httptest.NewRecorder()
	h.Create(w, r)
	return w.Code
}

func TestVisitCountsAVisitorOncePerDay(t *testing.T) {
	store := &fakeVisits{}
	h := NewVisitHandler(store, "", []string{"https://site"})
	visit(h, `{"path":"/","source":"www.LinkedIn.com"}`, "https://site", browser, "1.1.1.1")
	visit(h, `{"path":"/cv.pdf"}`, "https://site", browser, "1.1.1.1")
	visit(h, `{"path":"/"}`, "https://site", browser, "2.2.2.2")

	if len(store.recorded) != 3 || store.visitors != 2 {
		t.Fatalf("got %d views and %d visitors, want 3 and 2", len(store.recorded), store.visitors)
	}
	if store.recorded[0].Source != "linkedin.com" {
		t.Fatalf("source = %q", store.recorded[0].Source)
	}
	if !h.seen.isNew("another day", "1.1.1.1\x00"+browser) {
		t.Fatal("a returning visitor must count again on another day")
	}
}

func TestVisitIgnoresBotsAndOtherSites(t *testing.T) {
	store := &fakeVisits{}
	h := NewVisitHandler(store, "", []string{"https://site"})
	visit(h, `{"path":"/"}`, "https://site", "Googlebot/2.1", "1.1.1.1")
	visit(h, `{"path":"/"}`, "https://elsewhere", browser, "1.1.1.1")
	visit(h, `{"path":"/"}`, "", browser, "1.1.1.1")
	if len(store.recorded) != 0 {
		t.Fatalf("recorded %v", store.recorded)
	}
}

func TestVisitRejectsInvalidInput(t *testing.T) {
	h := NewVisitHandler(&fakeVisits{}, "", []string{"https://site"})
	for _, body := range []string{`{`, `{"path":"home"}`, `{"path":"/?q=secret"}`, `{"path":"/<b>"}`, `{"path":"/","source":"a b"}`} {
		if code := visit(h, body, "https://site", browser, "1.1.1.1"); code != http.StatusBadRequest {
			t.Errorf("%s: status %d", body, code)
		}
	}
}

func TestVisitDayFollowsWIB(t *testing.T) {
	if day := visitDay(time.Date(2026, 12, 24, 17, 30, 0, 0, time.UTC)); day != "2026-12-25" {
		t.Fatalf("day = %s", day)
	}
}
