package models

import "github.com/google/uuid"

type Post struct {
	ID uuid.UUID `json:"id"`
	PostInput
}

// PostInput is what the owner writes. Body is Markdown, Date is YYYY-MM-DD.
type PostInput struct {
	Slug      string   `json:"slug"`
	Title     string   `json:"title"`
	Excerpt   string   `json:"excerpt"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	Date      string   `json:"date"`
	Published bool     `json:"published"`
}
