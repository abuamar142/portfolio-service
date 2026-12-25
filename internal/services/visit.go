package services

import (
	"context"
	"fmt"

	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// VisitDays is the period the statistics cover.
const VisitDays = 30

type VisitService struct {
	pool *pgxpool.Pool
}

func NewVisitService(pool *pgxpool.Pool) *VisitService {
	return &VisitService{pool: pool}
}

// Record adds one view to the day's totals. day is YYYY-MM-DD.
func (s *VisitService) Record(ctx context.Context, day string, req models.RecordVisitRequest, newVisitor bool) error {
	batch := &pgx.Batch{}
	batch.Queue(
		`INSERT INTO stats.views (day, path, source, views) VALUES ($1::text::date, $2, $3, 1)
		 ON CONFLICT (day, path, source) DO UPDATE SET views = stats.views.views + 1`,
		day, req.Path, req.Source)
	if newVisitor {
		batch.Queue(
			`INSERT INTO stats.visitors (day, visitors) VALUES ($1::text::date, 1)
			 ON CONFLICT (day) DO UPDATE SET visitors = stats.visitors.visitors + 1`, day)
	}
	if err := s.pool.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("recording visit: %w", err)
	}
	return nil
}

// Stats returns the VisitDays days up to and including today (YYYY-MM-DD).
func (s *VisitService) Stats(ctx context.Context, today string) (*models.VisitStats, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT d::date, COALESCE(n.visitors, 0), COALESCE(v.views, 0)
		 FROM generate_series($1::text::date - ($2::int - 1), $1::text::date, '1 day') d
		 LEFT JOIN stats.visitors n ON n.day = d::date
		 LEFT JOIN (SELECT day, SUM(views)::int AS views FROM stats.views GROUP BY day) v ON v.day = d::date
		 ORDER BY d`, today, VisitDays)
	if err != nil {
		return nil, fmt.Errorf("listing daily visits: %w", err)
	}
	daily, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.VisitDay])
	if err != nil {
		return nil, fmt.Errorf("reading daily visits: %w", err)
	}

	pages, err := s.top(ctx, "path", today)
	if err != nil {
		return nil, err
	}
	sources, err := s.top(ctx, "source", today)
	if err != nil {
		return nil, err
	}
	return &models.VisitStats{Daily: daily, Pages: pages, Sources: sources}, nil
}

// top sums the views per value of column, which must be a constant.
func (s *VisitService) top(ctx context.Context, column, today string) ([]models.VisitCount, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+column+`, SUM(views)::int FROM stats.views
		 WHERE day > $1::text::date - $2::int AND `+column+` <> ''
		 GROUP BY 1 ORDER BY 2 DESC, 1`, today, VisitDays)
	if err != nil {
		return nil, fmt.Errorf("listing visits by %s: %w", column, err)
	}
	counts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.VisitCount])
	if err != nil {
		return nil, fmt.Errorf("reading visits by %s: %w", column, err)
	}
	return counts, nil
}
