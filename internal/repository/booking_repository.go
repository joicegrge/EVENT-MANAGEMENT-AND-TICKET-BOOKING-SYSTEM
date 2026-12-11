package repository

import (
	"context"
	"fmt"

	"eventbooking/ent"
	"eventbooking/ent/booking"
	"eventbooking/ent/event"
	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
)

// BookingRepository is the contract the service layer depends on.
// Book and Cancel run inside a database transaction: either every step
// (reserve tickets, write booking) happens, or none of them do.
type BookingRepository interface {
	Book(ctx context.Context, attendeeID, eventID, numTickets int) (*model.Booking, error)
	Cancel(ctx context.Context, id int) (*model.Booking, error)
	GetByID(ctx context.Context, id int) (*model.Booking, error)
	ListByEvent(ctx context.Context, eventID int, p model.PageParams) ([]*model.Booking, int, error)
}

type bookingRepository struct {
	client *ent.Client
}

func NewBookingRepository(client *ent.Client) BookingRepository {
	return &bookingRepository{client: client}
}

func toBooking(b *ent.Booking) *model.Booking {
	out := &model.Booking{
		ID:          b.ID,
		NumTickets:  b.NumTickets,
		BookingDate: b.BookingDate,
		Status:      string(b.Status),
		EventID:     b.EventID,
		AttendeeID:  b.AttendeeID,
	}
	if b.Edges.Event != nil {
		out.EventName = b.Edges.Event.Name
	}
	if b.Edges.Attendee != nil {
		out.AttendeeName = b.Edges.Attendee.Name
	}
	return out
}

// Book reserves tickets and creates the booking in ONE transaction.
func (r *bookingRepository) Book(ctx context.Context, attendeeID, eventID, numTickets int) (*model.Booking, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin booking tx: %w", err)
	}
	id, err := bookInTx(ctx, tx, attendeeID, eventID, numTickets)
	if err != nil {
		rollback(tx)
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit booking: %w", err)
	}
	return r.GetByID(ctx, id)
}

// bookInTx is the overbooking guard.
// The UPDATE only matches when enough tickets remain, and Postgres locks the event row,
// so two users booking the last seat cannot both succeed.
func bookInTx(ctx context.Context, tx *ent.Tx, attendeeID, eventID, n int) (int, error) {
	updated, err := tx.Event.Update().
		Where(
			event.ID(eventID),
			event.StatusEQ(event.StatusUpcoming),
			event.AvailableTicketsGTE(n),
		).
		AddAvailableTickets(-n).
		Save(ctx)
	if err != nil {
		return 0, fmt.Errorf("reserve tickets: %w", err)
	}
	if updated == 0 {
		// Nothing matched: work out the reason for a clear message.
		ev, err := tx.Event.Get(ctx, eventID)
		if err != nil {
			if ent.IsNotFound(err) {
				return 0, apperr.NotFound("event with id %d not found", eventID)
			}
			return 0, fmt.Errorf("load event: %w", err)
		}
		if ev.Status != event.StatusUpcoming {
			return 0, apperr.Conflict("event is %s; bookings are closed", ev.Status)
		}
		if ev.AvailableTickets == 0 {
			return 0, apperr.Conflict("event %d is sold out", eventID)
		}
		return 0, apperr.Conflict("only %d ticket(s) left, cannot book %d", ev.AvailableTickets, n)
	}

	b, err := tx.Booking.Create().
		SetAttendeeID(attendeeID).
		SetEventID(eventID).
		SetNumTickets(n).
		SetStatus(booking.StatusConfirmed).
		Save(ctx)
	if err != nil {
		return 0, fmt.Errorf("create booking: %w", err)
	}
	return b.ID, nil
}

// Cancel marks a booking cancelled and returns its tickets, in ONE transaction.
func (r *bookingRepository) Cancel(ctx context.Context, id int) (*model.Booking, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cancel tx: %w", err)
	}
	if err := cancelInTx(ctx, tx, id); err != nil {
		rollback(tx)
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit cancel: %w", err)
	}
	return r.GetByID(ctx, id)
}

func cancelInTx(ctx context.Context, tx *ent.Tx, id int) error {
	b, err := tx.Booking.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return apperr.NotFound("booking with id %d not found", id)
		}
		return fmt.Errorf("load booking: %w", err)
	}
	// Conditional update: only a confirmed booking can be cancelled, so tickets cannot be returned twice.
	updated, err := tx.Booking.Update().
		Where(booking.ID(id), booking.StatusEQ(booking.StatusConfirmed)).
		SetStatus(booking.StatusCancelled).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}
	if updated == 0 {
		return apperr.Conflict("booking %d is already cancelled", id)
	}
	if _, err := tx.Event.UpdateOneID(b.EventID).
		AddAvailableTickets(b.NumTickets).
		Save(ctx); err != nil {
		return fmt.Errorf("restore tickets: %w", err)
	}
	return nil
}

func rollback(tx *ent.Tx) {
	// Rollback after a failed step; the original error is what the caller returns.
	_ = tx.Rollback()
}

func (r *bookingRepository) GetByID(ctx context.Context, id int) (*model.Booking, error) {
	b, err := r.client.Booking.Query().
		Where(booking.ID(id)).
		WithEvent().
		WithAttendee().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperr.NotFound("booking with id %d not found", id)
		}
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return toBooking(b), nil
}

func (r *bookingRepository) ListByEvent(ctx context.Context, eventID int, p model.PageParams) ([]*model.Booking, int, error) {
	q := r.client.Booking.Query().Where(booking.EventID(eventID))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count event bookings: %w", err)
	}
	rows, err := q.WithEvent().
		WithAttendee().
		Order(ent.Desc(booking.FieldBookingDate)).
		Offset(p.Offset()).
		Limit(p.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list event bookings: %w", err)
	}
	out := make([]*model.Booking, 0, len(rows))
	for _, b := range rows {
		out = append(out, toBooking(b))
	}
	return out, total, nil
}
