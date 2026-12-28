package models

import "github.com/google/uuid"

const (
	PostArticle = "article"
	PostNews    = "news"
)

// PostPage narrows a list that is sorted newest first. The zero value is all of it.
type PostPage struct {
	// Before is a day, YYYY-MM-DD; only older posts are listed.
	Before string
	// Limit is the most posts to list, 0 for no limit.
	Limit int
}

type Post struct {
	ID uuid.UUID `json:"id"`
	// Kind is PostArticle for a blog post and PostNews for a daily digest.
	Kind string `json:"kind"`
	PostInput
}

// PostWithVotes is what the owner sees. The public list leaves the votes out:
// the site is rebuilt whenever that list changes.
type PostWithVotes struct {
	Post
	Helpful   int `json:"helpful"`
	Unhelpful int `json:"unhelpful"`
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
	// EN is the English version. An update without it keeps the stored one.
	EN *PostText `json:"en"`
}

type PostText struct {
	Title   string `json:"title,omitempty"`
	Excerpt string `json:"excerpt,omitempty"`
	Body    string `json:"body,omitempty"`
}

type PostVoteRequest struct {
	Helpful *bool `json:"helpful"`
}
