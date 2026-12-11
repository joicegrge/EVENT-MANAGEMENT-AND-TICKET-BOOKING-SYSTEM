package service

import (
	"context"
	"time"

	"eventbooking/internal/model"
	"eventbooking/internal/repository"
)

// ReportService is what the handler depends on. Reports are read-only.
type ReportService interface {
	UpcomingEvents(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error)
	EventsWithAvailableTickets(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error)
	FullEvents(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error)
	TicketSummary(ctx context.Context) ([]model.EventTicketSummary, error)
	AttendeesWithMostTickets(ctx context.Context) ([]model.AttendeeTicketTotal, error)
}

type reportService struct {
	repo repository.ReportRepository
}

func NewReportService(repo repository.ReportRepository) ReportService {
	return &reportService{repo: repo}
}

// today is midnight UTC, matching how event dates are stored.
func today() time.Time {
	return time.Now().UTC().Truncate(24 * time.Hour)
}

func (s *reportService) UpcomingEvents(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error) {
	rows, total, err := s.repo.UpcomingEvents(ctx, today(), p)
	if err != nil {
		return model.PageResult[*model.Event]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *reportService) EventsWithAvailableTickets(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error) {
	rows, total, err := s.repo.EventsWithAvailableTickets(ctx, today(), p)
	if err != nil {
		return model.PageResult[*model.Event]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *reportService) FullEvents(ctx context.Context, p model.PageParams) (model.PageResult[*model.Event], error) {
	rows, total, err := s.repo.FullEvents(ctx, p)
	if err != nil {
		return model.PageResult[*model.Event]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *reportService) TicketSummary(ctx context.Context) ([]model.EventTicketSummary, error) {
	return s.repo.TicketSummaryPerEvent(ctx)
}

func (s *reportService) AttendeesWithMostTickets(ctx context.Context) ([]model.AttendeeTicketTotal, error) {
	return s.repo.AttendeesWithMostTickets(ctx)
}
