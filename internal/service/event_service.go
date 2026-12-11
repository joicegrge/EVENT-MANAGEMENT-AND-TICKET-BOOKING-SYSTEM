package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
	"eventbooking/internal/repository"
)

var hhmmRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

const dateLayout = "2006-01-02"

// EventService is what the handler depends on.
type EventService interface {
	Create(ctx context.Context, in model.EventInput) (*model.Event, error)
	Get(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, p model.PageParams, f model.EventFilter) (model.PageResult[*model.Event], error)
	Update(ctx context.Context, id int, in model.EventInput) (*model.Event, error)
	Delete(ctx context.Context, id int) error
}

type eventService struct {
	events repository.EventRepository
	venues repository.VenueRepository
}

func NewEventService(events repository.EventRepository, venues repository.VenueRepository) EventService {
	return &eventService{events: events, venues: venues}
}

// validateEvent checks the event fields and the venue rules. It returns the cleaned model.
// isNew is true on create: a new event may not be scheduled in the past.
func (s *eventService) validateEvent(ctx context.Context, in model.EventInput, isNew bool) (*model.Event, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, apperr.Validation("name is required")
	}

	date, err := time.Parse(dateLayout, strings.TrimSpace(in.EventDate))
	if err != nil {
		return nil, apperr.Validation("event_date must be in YYYY-MM-DD format")
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if isNew && date.Before(today) {
		return nil, apperr.Validation("event_date cannot be in the past")
	}

	start := strings.TrimSpace(in.StartTime)
	end := strings.TrimSpace(in.EndTime)
	if !hhmmRe.MatchString(start) {
		return nil, apperr.Validation("start_time must be HH:MM (24-hour)")
	}
	if !hhmmRe.MatchString(end) {
		return nil, apperr.Validation("end_time must be HH:MM (24-hour)")
	}
	if end <= start { // zero-padded HH:MM compares correctly as text
		return nil, apperr.Validation("end_time must be after start_time")
	}

	if in.TotalCapacity <= 0 {
		return nil, apperr.Validation("total_capacity must be greater than 0")
	}

	// An event must belong to a real venue.
	venue, err := s.venues.GetByID(ctx, in.VenueID)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return nil, apperr.Validation("venue_id %d does not exist", in.VenueID)
		}
		return nil, err
	}
	// Ticket capacity may not exceed the venue's maximum capacity.
	if in.TotalCapacity > venue.MaxCapacity {
		return nil, apperr.Validation("total_capacity %d exceeds venue capacity %d", in.TotalCapacity, venue.MaxCapacity)
	}

	status := in.Status
	if status == "" {
		status = "upcoming"
	}
	return &model.Event{
		Name:          name,
		Description:   strings.TrimSpace(in.Description),
		EventDate:     date.Format(dateLayout),
		StartTime:     start,
		EndTime:       end,
		VenueID:       in.VenueID,
		TotalCapacity: in.TotalCapacity,
		Status:        status,
	}, nil
}

func (s *eventService) Create(ctx context.Context, in model.EventInput) (*model.Event, error) {
	e, err := s.validateEvent(ctx, in, true)
	if err != nil {
		return nil, err
	}
	// A brand-new event has no bookings yet, so every ticket is available.
	e.AvailableTickets = e.TotalCapacity
	return s.events.Create(ctx, e)
}

func (s *eventService) Get(ctx context.Context, id int) (*model.Event, error) {
	return s.events.GetByID(ctx, id)
}

func (s *eventService) List(ctx context.Context, p model.PageParams, f model.EventFilter) (model.PageResult[*model.Event], error) {
	f.Search = strings.TrimSpace(f.Search)
	rows, total, err := s.events.List(ctx, p, f)
	if err != nil {
		return model.PageResult[*model.Event]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *eventService) Update(ctx context.Context, id int, in model.EventInput) (*model.Event, error) {
	current, err := s.events.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	e, err := s.validateEvent(ctx, in, false)
	if err != nil {
		return nil, err
	}
	// Tickets already sold must stay sold: keep booked = old capacity - old available,
	// then recompute available from the new capacity.
	booked := current.TotalCapacity - current.AvailableTickets
	if e.TotalCapacity < booked {
		return nil, apperr.Conflict("total_capacity %d is below the %d tickets already booked", e.TotalCapacity, booked)
	}
	e.AvailableTickets = e.TotalCapacity - booked
	return s.events.Update(ctx, id, e)
}

func (s *eventService) Delete(ctx context.Context, id int) error {
	if _, err := s.events.GetByID(ctx, id); err != nil {
		return err
	}
	n, err := s.events.ConfirmedBookingCount(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("event %d has %d confirmed booking(s); cancel them first", id, n)
	}
	return s.events.Delete(ctx, id)
}
