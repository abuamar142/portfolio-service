package handlers

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/abuamar142/portfolio-service/internal/middleware"
	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/abuamar142/portfolio-service/internal/response"
)

type visitStore interface {
	Record(ctx context.Context, day string, req models.RecordVisitRequest, newVisitor bool) error
	Stats(ctx context.Context, today string) (*models.VisitStats, error)
}

// VisitHandler counts visits without storing who made them.
type VisitHandler struct {
	store   visitStore
	ownerID string
	origins siteOrigins
	seen    *dailyVisitors
}

func NewVisitHandler(store visitStore, ownerID string, allowedOrigins []string) *VisitHandler {
	return &VisitHandler{store: store, ownerID: ownerID, origins: newSiteOrigins(allowedOrigins), seen: &dailyVisitors{}}
}

// siteOrigins are the sites whose visitors count.
type siteOrigins map[string]bool

func newSiteOrigins(allowed []string) siteOrigins {
	origins := make(siteOrigins, len(allowed))
	for _, origin := range allowed {
		origins[origin] = true
	}
	return origins
}

// visitor reports whether a person on one of the sites sent the request.
func (o siteOrigins) visitor(r *http.Request) bool {
	agent := r.UserAgent()
	return o[r.Header.Get("Origin")] && agent != "" && !bot.MatchString(agent)
}

// wib is the owner's day; Indonesia has no daylight saving time.
var wib = time.FixedZone("WIB", 7*60*60)

func visitDay(now time.Time) string { return now.In(wib).Format("2006-01-02") }

// maxVisitors bounds the memory one day can take.
const maxVisitors = 100_000

// dailyVisitors remembers who was already counted today, in memory only and as a
// hash with a random salt that is thrown away with the day.
type dailyVisitors struct {
	mu   sync.Mutex
	day  string
	salt [32]byte
	seen map[[32]byte]struct{}
}

func (d *dailyVisitors) isNew(day, visitor string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.day != day {
		d.day = day
		d.seen = make(map[[32]byte]struct{})
		_, _ = rand.Read(d.salt[:]) // never fails since Go 1.24
	}
	key := sha256.Sum256(append(d.salt[:], visitor...))
	if _, ok := d.seen[key]; ok || len(d.seen) >= maxVisitors {
		return false
	}
	d.seen[key] = struct{}{}
	return true
}

var (
	visitPath   = regexp.MustCompile(`^/[A-Za-z0-9/_.-]{0,199}$`)
	visitSource = regexp.MustCompile(`^[a-z0-9.-]{0,100}$`)
	bot         = regexp.MustCompile(`(?i)bot|crawl|spider|preview|headless|lighthouse`)
)

// Create godoc
// @Summary      Count a visit
// @Description  Public. Only daily totals are stored; bots and other sites are ignored.
// @Tags         visits
// @Accept       json
// @Param        body body models.RecordVisitRequest true "Opened page"
// @Success      204
// @Failure      400 {object} response.Response
// @Router       /visits [post]
func (h *VisitHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.RecordVisitRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "invalid request body", "")
		return
	}
	req.Source = strings.TrimPrefix(strings.ToLower(req.Source), "www.")
	if !visitPath.MatchString(req.Path) || !visitSource.MatchString(req.Source) {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid path or source", "")
		return
	}

	if h.origins.visitor(r) {
		day := visitDay(time.Now())
		isNew := h.seen.isNew(day, middleware.ClientIP(r)+"\x00"+r.UserAgent())
		if err := h.store.Record(r.Context(), day, req, isNew); err != nil {
			log.Printf("visits: %v", err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// Stats godoc
// @Summary      Visitor statistics (owner only)
// @Description  Daily totals, pages and linking sites of the last 30 days
// @Tags         visits
// @Produce      json
// @Success      200 {object} models.VisitStats
// @Failure      401 {object} response.Response
// @Failure      403 {object} response.Response
// @Router       /visits [get]
func (h *VisitHandler) Stats(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil || h.ownerID == "" || user.ID.String() != h.ownerID {
		response.Error(w, http.StatusForbidden, "OWNER_ONLY", "only the owner can read visits", "")
		return
	}
	stats, err := h.store.Stats(r.Context(), visitDay(time.Now()))
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load visits", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, "visits retrieved", stats)
}
