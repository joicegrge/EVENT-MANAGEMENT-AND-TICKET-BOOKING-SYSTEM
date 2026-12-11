package model

import "time"

// Attendee is the shape every layer uses (and the JSON we return).
type Attendee struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	RegisteredAt time.Time `json:"registered_at"`
}

// AttendeeInput is the request body for create (POST) and update (PUT).
type AttendeeInput struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Phone string `json:"phone" binding:"required"`
}
