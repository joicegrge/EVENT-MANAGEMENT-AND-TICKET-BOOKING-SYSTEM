package service

import (
	"context"
	"regexp"
	"strings"

	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
	"eventbooking/internal/repository"
)

// Business rules for attendees. Kept as plain regex here (not in the handler).
var (
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	phoneRe = regexp.MustCompile(`^\+?[0-9][0-9 -]{6,18}$`)
)

// AttendeeService is what the handler depends on.
type AttendeeService interface {
	Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error)
	Get(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, p model.PageParams, search string) (model.PageResult[*model.Attendee], error)
	Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error)
	Bookings(ctx context.Context, id int, p model.PageParams) (model.PageResult[*model.Booking], error)
}

type attendeeService struct {
	repo repository.AttendeeRepository
}

func NewAttendeeService(repo repository.AttendeeRepository) AttendeeService {
	return &attendeeService{repo: repo}
}

// cleanAttendee trims, normalises and validates input.
// Email is stored lower-case so "A@x.com" and "a@x.com" count as the same person.
func cleanAttendee(in model.AttendeeInput) (*model.Attendee, error) {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	phone := strings.TrimSpace(in.Phone)
	switch {
	case name == "":
		return nil, apperr.Validation("name is required")
	case email == "":
		return nil, apperr.Validation("email is required")
	case !emailRe.MatchString(email):
		return nil, apperr.Validation("email must be a valid email address")
	case phone == "":
		return nil, apperr.Validation("phone is required")
	case !phoneRe.MatchString(phone):
		return nil, apperr.Validation("phone must be 7-20 digits, optionally starting with + and containing spaces or dashes")
	}
	return &model.Attendee{Name: name, Email: email, Phone: phone}, nil
}

func (s *attendeeService) Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := cleanAttendee(in)
	if err != nil {
		return nil, err
	}
	exists, err := s.repo.ExistsByEmail(ctx, a.Email, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.Duplicate("an attendee with email %q already exists", a.Email)
	}
	return s.repo.Create(ctx, a)
}

func (s *attendeeService) Get(ctx context.Context, id int) (*model.Attendee, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *attendeeService) List(ctx context.Context, p model.PageParams, search string) (model.PageResult[*model.Attendee], error) {
	rows, total, err := s.repo.List(ctx, p, strings.TrimSpace(search))
	if err != nil {
		return model.PageResult[*model.Attendee]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *attendeeService) Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := cleanAttendee(in)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	exists, err := s.repo.ExistsByEmail(ctx, a.Email, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.Duplicate("an attendee with email %q already exists", a.Email)
	}
	return s.repo.Update(ctx, id, a)
}

func (s *attendeeService) Bookings(ctx context.Context, id int, p model.PageParams) (model.PageResult[*model.Booking], error) {
	// 404 first if the attendee does not exist, so an empty list means "no bookings", not "no such person".
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return model.PageResult[*model.Booking]{}, err
	}
	rows, total, err := s.repo.ListBookings(ctx, id, p)
	if err != nil {
		return model.PageResult[*model.Booking]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}
