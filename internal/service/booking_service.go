package service

import (
	"context"
	"errors"
	"time"

	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
	"eventbooking/internal/repository"
)

// BookingService is what the handler depends on.
type BookingService interface {
	Book(ctx context.Context, in model.BookingInput) (*model.Booking, error)
	Cancel(ctx context.Context, id int) (*model.Booking, error)
	Get(ctx context.Context, id int) (*model.Booking, error)
	ForEvent(ctx context.Context, eventID int, p model.PageParams) (model.PageResult[*model.Booking], error)
}

// invalidReference turns "not found" for an id given in a request body into a 400,
// because the client sent a bad reference, not a bad URL.
func invalidReference(err error, field string, id int) error {
	if errors.Is(err, apperr.ErrNotFound) {
		return apperr.Validation("%s %d does not exist", field, id)
	}
	return err
}

type bookingService struct {
	bookings  repository.BookingRepository
	attendees repository.AttendeeRepository
	events    repository.EventRepository
}

func NewBookingService(
	bookings repository.BookingRepository,
	attendees repository.AttendeeRepository,
	events repository.EventRepository,
) BookingService {
	return &bookingService{bookings: bookings, attendees: attendees, events: events}
}

func (s *bookingService) Book(ctx context.Context, in model.BookingInput) (*model.Booking, error) {
	if in.NumTickets <= 0 {
		return nil, apperr.Validation("num_tickets must be greater than 0")
	}
	// The attendee and event ids come from the request body, so a missing one is a 400.
	if _, err := s.attendees.GetByID(ctx, in.AttendeeID); err != nil {
		return nil, invalidReference(err, "attendee_id", in.AttendeeID)
	}
	ev, err := s.events.GetByID(ctx, in.EventID)
	if err != nil {
		return nil, invalidReference(err, "event_id", in.EventID)
	}
	// Business rules that are easy to read before the transaction starts.
	if ev.Status != "upcoming" {
		return nil, apperr.Conflict("event is %s; bookings are closed", ev.Status)
	}
	eventDate, err := time.Parse("2006-01-02", ev.EventDate)
	if err == nil && eventDate.Before(time.Now().UTC().Truncate(24*time.Hour)) {
		return nil, apperr.Conflict("event %d has already taken place", ev.ID)
	}
	// The repository re-checks tickets inside the transaction, so this is safe under concurrency.
	return s.bookings.Book(ctx, in.AttendeeID, in.EventID, in.NumTickets)
}

func (s *bookingService) Cancel(ctx context.Context, id int) (*model.Booking, error) {
	return s.bookings.Cancel(ctx, id)
}

func (s *bookingService) Get(ctx context.Context, id int) (*model.Booking, error) {
	return s.bookings.GetByID(ctx, id)
}

func (s *bookingService) ForEvent(ctx context.Context, eventID int, p model.PageParams) (model.PageResult[*model.Booking], error) {
	// 404 if the event does not exist, so an empty list means "no bookings".
	if _, err := s.events.GetByID(ctx, eventID); err != nil {
		return model.PageResult[*model.Booking]{}, err
	}
	rows, total, err := s.bookings.ListByEvent(ctx, eventID, p)
	if err != nil {
		return model.PageResult[*model.Booking]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}
