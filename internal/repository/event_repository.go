package repository

import (
	"context"
	"fmt"
	"time"

	"eventbooking/ent"
	"eventbooking/ent/booking"
	"eventbooking/ent/event"
	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
)

const dateLayout = "2006-01-02"

// EventRepository is the contract the service layer depends on.
type EventRepository interface {
	Create(ctx context.Context, e *model.Event) (*model.Event, error)
	GetByID(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, p model.PageParams, f model.EventFilter) ([]*model.Event, int, error)
	Update(ctx context.Context, id int, e *model.Event) (*model.Event, error)
	Delete(ctx context.Context, id int) error
	ConfirmedBookingCount(ctx context.Context, id int) (int, error)
}

type eventRepository struct {
	client *ent.Client
}

func NewEventRepository(client *ent.Client) EventRepository {
	return &eventRepository{client: client}
}

func toEvent(e *ent.Event) *model.Event {
	out := &model.Event{
		ID:               e.ID,
		Name:             e.Name,
		Description:      e.Description,
		EventDate:        e.EventDate.Format(dateLayout),
		StartTime:        e.StartTime,
		EndTime:          e.EndTime,
		VenueID:          e.VenueID,
		TotalCapacity:    e.TotalCapacity,
		AvailableTickets: e.AvailableTickets,
		Status:           string(e.Status),
	}
	if e.Edges.Venue != nil {
		out.VenueName = e.Edges.Venue.Name
	}
	return out
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, apperr.Validation("event_date must be in YYYY-MM-DD format")
	}
	return t, nil
}

func (r *eventRepository) Create(ctx context.Context, m *model.Event) (*model.Event, error) {
	d, err := parseDate(m.EventDate)
	if err != nil {
		return nil, err
	}
	e, err := r.client.Event.Create().
		SetName(m.Name).
		SetDescription(m.Description).
		SetEventDate(d).
		SetStartTime(m.StartTime).
		SetEndTime(m.EndTime).
		SetVenueID(m.VenueID).
		SetTotalCapacity(m.TotalCapacity).
		SetAvailableTickets(m.AvailableTickets).
		SetStatus(event.Status(m.Status)).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return r.GetByID(ctx, e.ID)
}

func (r *eventRepository) GetByID(ctx context.Context, id int) (*model.Event, error) {
	e, err := r.client.Event.Query().
		Where(event.ID(id)).
		WithVenue().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperr.NotFound("event with id %d not found", id)
		}
		return nil, fmt.Errorf("get event: %w", err)
	}
	return toEvent(e), nil
}

// List applies search, date and status filters, then pagination.
// WithVenue is eager loading: venue names come back in the same query.
func (r *eventRepository) List(ctx context.Context, p model.PageParams, f model.EventFilter) ([]*model.Event, int, error) {
	q := r.client.Event.Query()
	if f.Search != "" {
		q = q.Where(event.NameContainsFold(f.Search))
	}
	if f.Status != "" {
		q = q.Where(event.StatusEQ(event.Status(f.Status)))
	}
	if f.VenueID > 0 {
		q = q.Where(event.VenueID(f.VenueID))
	}
	if f.Date != "" {
		d, err := parseDate(f.Date)
		if err != nil {
			return nil, 0, err
		}
		q = q.Where(event.EventDateEQ(d))
	}
	if f.DateFrom != "" {
		d, err := parseDate(f.DateFrom)
		if err != nil {
			return nil, 0, err
		}
		q = q.Where(event.EventDateGTE(d))
	}
	if f.DateTo != "" {
		d, err := parseDate(f.DateTo)
		if err != nil {
			return nil, 0, err
		}
		q = q.Where(event.EventDateLTE(d))
	}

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

func (r *eventRepository) Update(ctx context.Context, id int, m *model.Event) (*model.Event, error) {
	d, err := parseDate(m.EventDate)
	if err != nil {
		return nil, err
	}
	_, err = r.client.Event.UpdateOneID(id).
		SetName(m.Name).
		SetDescription(m.Description).
		SetEventDate(d).
		SetStartTime(m.StartTime).
		SetEndTime(m.EndTime).
		SetVenueID(m.VenueID).
		SetTotalCapacity(m.TotalCapacity).
		SetAvailableTickets(m.AvailableTickets).
		SetStatus(event.Status(m.Status)).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperr.NotFound("event with id %d not found", id)
		}
		return nil, fmt.Errorf("update event: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *eventRepository) Delete(ctx context.Context, id int) error {
	if err := r.client.Event.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return apperr.NotFound("event with id %d not found", id)
		}
		if ent.IsConstraintError(err) {
			// Cancelled bookings still reference the event, so the foreign key blocks the delete.
			return apperr.Conflict("event %d has bookings and cannot be deleted", id)
		}
		return fmt.Errorf("delete event: %w", err)
	}
	return nil
}

// ConfirmedBookingCount counts bookings that still hold tickets.
func (r *eventRepository) ConfirmedBookingCount(ctx context.Context, id int) (int, error) {
	n, err := r.client.Booking.Query().
		Where(booking.EventID(id), booking.StatusEQ(booking.StatusConfirmed)).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count event bookings: %w", err)
	}
	return n, nil
}
