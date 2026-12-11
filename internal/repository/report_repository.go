package repository

import (
	"context"
	"fmt"
	"time"

	"eventbooking/ent"
	"eventbooking/ent/attendee"
	"eventbooking/ent/booking"
	"eventbooking/ent/event"
	"eventbooking/internal/model"
)

// ReportRepository holds the required read-only queries from the brief.
type ReportRepository interface {
	UpcomingEvents(ctx context.Context, today time.Time, p model.PageParams) ([]*model.Event, int, error)
	EventsWithAvailableTickets(ctx context.Context, today time.Time, p model.PageParams) ([]*model.Event, int, error)
	FullEvents(ctx context.Context, p model.PageParams) ([]*model.Event, int, error)
	TicketSummaryPerEvent(ctx context.Context) ([]model.EventTicketSummary, error)
	AttendeesWithMostTickets(ctx context.Context) ([]model.AttendeeTicketTotal, error)
}

type reportRepository struct {
	client *ent.Client
}

func NewReportRepository(client *ent.Client) ReportRepository {
	return &reportRepository{client: client}
}

// pageEvents counts and pages an event query, with the venue loaded (eager loading).
func pageEvents(ctx context.Context, q *ent.EventQuery, p model.PageParams) ([]*model.Event, int, error) {
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count events: %w", err)
	}
	rows, err := q.WithVenue().
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldStartTime)).
		Offset(p.Offset()).
		Limit(p.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list events: %w", err)
	}
	out := make([]*model.Event, 0, len(rows))
	for _, e := range rows {
		out = append(out, toEvent(e))
	}
	return out, total, nil
}

// Upcoming: events today or later that are still scheduled.
func (r *reportRepository) UpcomingEvents(ctx context.Context, today time.Time, p model.PageParams) ([]*model.Event, int, error) {
	q := r.client.Event.Query().Where(
		event.EventDateGTE(today),
		event.StatusEQ(event.StatusUpcoming),
	)
	return pageEvents(ctx, q, p)
}

// Available: upcoming events that still have at least one ticket.
func (r *reportRepository) EventsWithAvailableTickets(ctx context.Context, today time.Time, p model.PageParams) ([]*model.Event, int, error) {
	q := r.client.Event.Query().Where(
		event.EventDateGTE(today),
		event.StatusEQ(event.StatusUpcoming),
		event.AvailableTicketsGT(0),
	)
	return pageEvents(ctx, q, p)
}

// Full: events with zero tickets left (and not cancelled).
func (r *reportRepository) FullEvents(ctx context.Context, p model.PageParams) ([]*model.Event, int, error) {
	q := r.client.Event.Query().Where(
		event.AvailableTicketsEQ(0),
		event.StatusNEQ(event.StatusCancelled),
	)
	return pageEvents(ctx, q, p)
}

// TicketSummaryPerEvent sums confirmed bookings per event (eager loads bookings, then sums in Go).
func (r *reportRepository) TicketSummaryPerEvent(ctx context.Context) ([]model.EventTicketSummary, error) {
	rows, err := r.client.Event.Query().
		WithBookings().
		Order(ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("ticket summary: %w", err)
	}
	out := make([]model.EventTicketSummary, 0, len(rows))
	for _, e := range rows {
		sum := 0
		for _, b := range e.Edges.Bookings {
			if b.Status == booking.StatusConfirmed {
				sum += b.NumTickets
			}
		}
		out = append(out, model.EventTicketSummary{
			EventID:       e.ID,
			EventName:     e.Name,
			TotalCapacity: e.TotalCapacity,
			TicketsBooked: sum,
		})
	}
	return out, nil
}

// AttendeesWithMostTickets returns everyone tied for the highest confirmed ticket count.
func (r *reportRepository) AttendeesWithMostTickets(ctx context.Context) ([]model.AttendeeTicketTotal, error) {
	rows, err := r.client.Attendee.Query().
		WithBookings().
		Order(ent.Asc(attendee.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("attendee totals: %w", err)
	}
	totals := make([]model.AttendeeTicketTotal, 0, len(rows))
	best := 0
	for _, a := range rows {
		sum := 0
		for _, b := range a.Edges.Bookings {
			if b.Status == booking.StatusConfirmed {
				sum += b.NumTickets
			}
		}
		if sum > best {
			best = sum
		}
		totals = append(totals, model.AttendeeTicketTotal{
			AttendeeID:    a.ID,
			Name:          a.Name,
			Email:         a.Email,
			TicketsBooked: sum,
		})
	}
	// Keep only the top holders; nobody qualifies if nobody holds any tickets.
	top := make([]model.AttendeeTicketTotal, 0)
	if best == 0 {
		return top, nil
	}
	for _, t := range totals {
		if t.TicketsBooked == best {
			top = append(top, t)
		}
	}
	return top, nil
}
