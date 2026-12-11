package model

import "time"

// Booking is the read model used by attendee, event and booking views.
type Booking struct {
	ID           int       `json:"id"`
	NumTickets   int       `json:"num_tickets"`
	BookingDate  time.Time `json:"booking_date"`
	Status       string    `json:"status"`
	EventID      int       `json:"event_id"`
	EventName    string    `json:"event_name"`
	AttendeeID   int       `json:"attendee_id"`
	AttendeeName string    `json:"attendee_name"`
}

// BookingInput is the request body for POST /bookings.
type BookingInput struct {
	AttendeeID int `json:"attendee_id" binding:"required,gt=0"`
	EventID    int `json:"event_id" binding:"required,gt=0"`
	NumTickets int `json:"num_tickets" binding:"required,gt=0"`
}
