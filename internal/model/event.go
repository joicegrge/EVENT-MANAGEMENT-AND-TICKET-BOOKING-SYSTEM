package model

// Event is the shape every layer uses (and the JSON we return).
// Dates are "YYYY-MM-DD" and times are "HH:MM" strings.
type Event struct {
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	EventDate        string `json:"event_date"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	VenueID          int    `json:"venue_id"`
	VenueName        string `json:"venue_name,omitempty"`
	TotalCapacity    int    `json:"total_capacity"`
	AvailableTickets int    `json:"available_tickets"`
	Status           string `json:"status"`
}

// EventInput is the request body for create (POST) and update (PUT).
type EventInput struct {
	Name          string `json:"name" binding:"required"`
	Description   string `json:"description"`
	EventDate     string `json:"event_date" binding:"required"`
	StartTime     string `json:"start_time" binding:"required"`
	EndTime       string `json:"end_time" binding:"required"`
	VenueID       int    `json:"venue_id" binding:"required,gt=0"`
	TotalCapacity int    `json:"total_capacity" binding:"required,gt=0"`
	Status        string `json:"status" binding:"omitempty,oneof=upcoming ongoing completed cancelled"`
}

// EventFilter holds the optional search and filter inputs for listing events.
type EventFilter struct {
	Search   string
	Date     string // exact date YYYY-MM-DD
	DateFrom string // YYYY-MM-DD
	DateTo   string // YYYY-MM-DD
	Status   string
	VenueID  int
}
