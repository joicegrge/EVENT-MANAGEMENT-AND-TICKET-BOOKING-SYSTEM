package model

// EventTicketSummary is one row of "total tickets booked per event".
type EventTicketSummary struct {
	EventID       int    `json:"event_id"`
	EventName     string `json:"event_name"`
	TotalCapacity int    `json:"total_capacity"`
	TicketsBooked int    `json:"tickets_booked"`
}

// AttendeeTicketTotal is one attendee with the number of tickets they hold.
type AttendeeTicketTotal struct {
	AttendeeID    int    `json:"attendee_id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	TicketsBooked int    `json:"tickets_booked"`
}
