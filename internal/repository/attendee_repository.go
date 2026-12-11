package repository

import (
	"context"
	"fmt"

	"eventbooking/ent"
	"eventbooking/ent/attendee"
	"eventbooking/ent/booking"
	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
)

// AttendeeRepository is the contract the service layer depends on.
type AttendeeRepository interface {
	Create(ctx context.Context, a *model.Attendee) (*model.Attendee, error)
	GetByID(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, p model.PageParams, search string) ([]*model.Attendee, int, error)
	Update(ctx context.Context, id int, a *model.Attendee) (*model.Attendee, error)
	ExistsByEmail(ctx context.Context, email string, excludeID int) (bool, error)
	ListBookings(ctx context.Context, attendeeID int, p model.PageParams) ([]*model.Booking, int, error)
}

type attendeeRepository struct {
	client *ent.Client
}

func NewAttendeeRepository(client *ent.Client) AttendeeRepository {
	return &attendeeRepository{client: client}
}

func toAttendee(e *ent.Attendee) *model.Attendee {
	return &model.Attendee{
		ID:           e.ID,
		Name:         e.Name,
		Email:        e.Email,
		Phone:        e.Phone,
		RegisteredAt: e.RegisteredAt,
	}
}

func (r *attendeeRepository) Create(ctx context.Context, a *model.Attendee) (*model.Attendee, error) {
	e, err := r.client.Attendee.Create().
		SetName(a.Name).
		SetEmail(a.Email).
		SetPhone(a.Phone).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, apperr.Duplicate("an attendee with email %q already exists", a.Email)
		}
		return nil, fmt.Errorf("create attendee: %w", err)
	}
	return toAttendee(e), nil
}

func (r *attendeeRepository) GetByID(ctx context.Context, id int) (*model.Attendee, error) {
	e, err := r.client.Attendee.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperr.NotFound("attendee with id %d not found", id)
		}
		return nil, fmt.Errorf("get attendee: %w", err)
	}
	return toAttendee(e), nil
}

// List searches name OR email (case-insensitive).
func (r *attendeeRepository) List(ctx context.Context, p model.PageParams, search string) ([]*model.Attendee, int, error) {
	q := r.client.Attendee.Query()
	if search != "" {
		q = q.Where(attendee.Or(
			attendee.NameContainsFold(search),
			attendee.EmailContainsFold(search),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count attendees: %w", err)
	}
	rows, err := q.Order(ent.Asc(attendee.FieldID)).
		Offset(p.Offset()).
		Limit(p.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list attendees: %w", err)
	}
	out := make([]*model.Attendee, 0, len(rows))
	for _, e := range rows {
		out = append(out, toAttendee(e))
	}
	return out, total, nil
}

func (r *attendeeRepository) Update(ctx context.Context, id int, a *model.Attendee) (*model.Attendee, error) {
	e, err := r.client.Attendee.UpdateOneID(id).
		SetName(a.Name).
		SetEmail(a.Email).
		SetPhone(a.Phone).
		Save(ctx)
	if err != nil {
		switch {
		case ent.IsNotFound(err):
			return nil, apperr.NotFound("attendee with id %d not found", id)
		case ent.IsConstraintError(err):
			return nil, apperr.Duplicate("an attendee with email %q already exists", a.Email)
		}
		return nil, fmt.Errorf("update attendee: %w", err)
	}
	return toAttendee(e), nil
}

// ExistsByEmail is case-insensitive; excludeID lets an update ignore itself.
func (r *attendeeRepository) ExistsByEmail(ctx context.Context, email string, excludeID int) (bool, error) {
	ok, err := r.client.Attendee.Query().
		Where(attendee.EmailEqualFold(email), attendee.IDNEQ(excludeID)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check attendee email: %w", err)
	}
	return ok, nil
}

// ListBookings eager-loads the event and attendee so names come in the same query.
func (r *attendeeRepository) ListBookings(ctx context.Context, attendeeID int, p model.PageParams) ([]*model.Booking, int, error) {
	q := r.client.Booking.Query().Where(booking.AttendeeID(attendeeID))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count attendee bookings: %w", err)
	}
	rows, err := q.WithEvent().WithAttendee().
		Order(ent.Desc(booking.FieldBookingDate)).
		Offset(p.Offset()).
		Limit(p.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list attendee bookings: %w", err)
	}
	out := make([]*model.Booking, 0, len(rows))
	for _, b := range rows {
		out = append(out, toBooking(b))
	}
	return out, total, nil
}
