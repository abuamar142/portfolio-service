package models

// RecordVisitRequest is one opened page or CV.
type RecordVisitRequest struct {
	Path string `json:"path"`
	// Source is the host of the site that linked here; empty for a direct visit
	// and for navigation inside the site.
	Source string `json:"source"`
}

type VisitDay struct {
	Day      CustomDate `json:"day"`
	Visitors int        `json:"visitors"`
	Views    int        `json:"views"`
}

type VisitCount struct {
	Name  string `json:"name"`
	Views int    `json:"views"`
}

// VisitStats covers the last Days days, today included. Visitors are counted
// per day, so somebody who returns on another day counts again.
type VisitStats struct {
	Daily   []VisitDay   `json:"daily"`
	Pages   []VisitCount `json:"pages"`
	Sources []VisitCount `json:"sources"`
}
