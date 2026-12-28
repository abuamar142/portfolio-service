package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/abuamar142/portfolio-service/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrSlugTaken means another post already has the address.
var ErrSlugTaken = errors.New("slug is already used by another post")

const postColumns = `id, kind, slug, title, excerpt, body, tags, to_char(date, 'YYYY-MM-DD'), published, en`

const postOrder = ` ORDER BY date DESC, created_at DESC, id`

type PostService struct {
	pool *pgxpool.Pool
}

func NewPostService(pool *pgxpool.Pool) *PostService {
	return &PostService{pool: pool}
}

// Public returns the posts of a kind a visitor may read on the given day, newest
// first.
func (s *PostService) Public(ctx context.Context, kind, today string, page models.PostPage) ([]models.Post, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+postColumns+` FROM blog.posts
		 WHERE kind = $1 AND published AND date <= $2::text::date
		   AND date < COALESCE(NULLIF($3::text, '')::date, 'infinity')`+postOrder+`
		 LIMIT NULLIF($4::int, 0)`, kind, today, page.Before, page.Limit)
	if err != nil {
		return nil, fmt.Errorf("listing posts: %w", err)
	}
	posts, err := pgx.CollectRows(rows, scanPost)
	if err != nil {
		return nil, fmt.Errorf("reading posts: %w", err)
	}
	return posts, nil
}

// All includes drafts and scheduled posts.
func (s *PostService) All(ctx context.Context) ([]models.PostWithVotes, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+postColumns+`, helpful, unhelpful FROM blog.posts`+postOrder)
	if err != nil {
		return nil, fmt.Errorf("listing posts: %w", err)
	}
	posts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.PostWithVotes, error) {
		var p models.PostWithVotes
		err := row.Scan(append(postFields(&p.Post), &p.Helpful, &p.Unhelpful)...)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("reading posts: %w", err)
	}
	return posts, nil
}

// Vote counts an opinion about a public post and ignores any other slug.
func (s *PostService) Vote(ctx context.Context, slug string, helpful bool, today string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE blog.posts SET helpful = helpful + ($2::boolean)::int,
		        unhelpful = unhelpful + (NOT $2::boolean)::int
		 WHERE slug = $1 AND published AND date <= $3::text::date`, slug, helpful, today)
	return err
}

func (s *PostService) Create(ctx context.Context, in models.PostInput) (models.Post, error) {
	return s.save(ctx,
		`INSERT INTO blog.posts (slug, title, excerpt, body, tags, date, published, en)
		 VALUES ($1, $2, $3, $4, $5, $6::text::date, $7, COALESCE($8::jsonb, '{}')) RETURNING `+postColumns,
		in.Slug, in.Title, in.Excerpt, in.Body, in.Tags, in.Date, in.Published, in.EN)
}

// Update returns pgx.ErrNoRows when the post does not exist.
func (s *PostService) Update(ctx context.Context, id uuid.UUID, in models.PostInput) (models.Post, error) {
	return s.save(ctx,
		`UPDATE blog.posts SET slug = $1, title = $2, excerpt = $3, body = $4, tags = $5,
		        date = $6::text::date, published = $7, en = COALESCE($8::jsonb, en),
		        updated_at = NOW()
		 WHERE id = $9 RETURNING `+postColumns,
		in.Slug, in.Title, in.Excerpt, in.Body, in.Tags, in.Date, in.Published, in.EN, id)
}

// Delete returns pgx.ErrNoRows when the post does not exist.
func (s *PostService) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := s.pool.Exec(ctx, `DELETE FROM blog.posts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting post: %w", err)
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *PostService) save(ctx context.Context, query string, args ...any) (models.Post, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return models.Post{}, fmt.Errorf("saving post: %w", err)
	}
	post, err := pgx.CollectExactlyOneRow(rows, scanPost)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return models.Post{}, ErrSlugTaken
	}
	if err != nil {
		return models.Post{}, fmt.Errorf("saving post: %w", err)
	}
	return post, nil
}

func scanPost(row pgx.CollectableRow) (models.Post, error) {
	var p models.Post
	err := row.Scan(postFields(&p)...)
	return p, err
}

// postFields are the scan targets of postColumns.
func postFields(p *models.Post) []any {
	return []any{&p.ID, &p.Kind, &p.Slug, &p.Title, &p.Excerpt, &p.Body, &p.Tags, &p.Date, &p.Published, &p.EN}
}
