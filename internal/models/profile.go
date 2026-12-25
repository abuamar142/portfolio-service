package models

import (
	"encoding/json"
	"time"
)

// Profile is the portfolio's identity block plus the four ordered lists that
// used to live in the Payload CMS (personalInfo, skills, experiences, projects,
// education). One request returns all of it: the homepage renders the whole
// set at once, so splitting it into five endpoints would only add round trips.
//
// JSON keys keep the camelCase the frontend already consumes (personalInfo,
// githubUrl, ...) so the switch from the CMS endpoint was a URL change, not a
// reshape of every component's props.
type Profile struct {
	PersonalInfo PersonalInfo `json:"personalInfo"`
	Skills       []Skill      `json:"skills"`
	Experiences  []Experience `json:"experiences"`
	Projects     []Project    `json:"projects"`
	Education    []Education  `json:"education"`
}

// PersonalInfo mirrors profile.personal_info — a single row (id = 1).
// about/bio carry both locales as two columns. Here and in the lists below, EN
// holds the English version of any other field, under its JSON name.
type PersonalInfo struct {
	Fullname  string          `json:"fullname"`
	Nickname  string          `json:"nickname"`
	Title     string          `json:"title"`
	Email     string          `json:"email"`
	Phone     string          `json:"phone"`
	Location  string          `json:"location"`
	Github    string          `json:"github"`
	Linkedin  string          `json:"linkedin"`
	Instagram string          `json:"instagram"`
	WhatsApp  string          `json:"whatsApp"`
	Website   string          `json:"website"`
	AboutID   string          `json:"about_id"`
	AboutEN   string          `json:"about_en"`
	BioID     string          `json:"bio_id"`
	BioEN     string          `json:"bio_en"`
	EN        json.RawMessage `json:"en"`
}

type Skill struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Level    string `json:"level"`
}

type Experience struct {
	Company      string          `json:"company"`
	Position     string          `json:"position"`
	Duration     string          `json:"duration"`
	Description  []string        `json:"description"`
	Technologies []string        `json:"technologies"`
	EN           json.RawMessage `json:"en"`
}

type Project struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Technologies []string `json:"technologies"`
	GithubURL    string   `json:"githubUrl"`
	// LiveURL is the deployed demo. Empty means the project only has source —
	// the UI renders a repo link and no demo CTA.
	LiveURL string `json:"liveUrl"`
	// StorySlug is the blog post about the project, empty while it is not public.
	StorySlug string          `json:"storySlug"`
	EN        json.RawMessage `json:"en"`
}

type Education struct {
	Institution string          `json:"institution"`
	Degree      string          `json:"degree"`
	Field       string          `json:"field"`
	Duration    string          `json:"duration"`
	GPA         string          `json:"gpa"`
	EN          json.RawMessage `json:"en"`
}

// ProfileResponse is what /api/v1/profile returns. UpdatedAt lets the frontend
// (and a human) tell when the data last changed without opening the database.
type ProfileResponse struct {
	Profile
	UpdatedAt time.Time `json:"updated_at"`
}
