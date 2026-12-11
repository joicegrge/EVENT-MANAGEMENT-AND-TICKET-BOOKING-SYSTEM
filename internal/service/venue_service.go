package service

import (
	"context"
	"strings"

	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
	"eventbooking/internal/repository"
)

// VenueService is what the handler depends on. No gin, no ent in this file.
type VenueService interface {
	Create(ctx context.Context, in model.VenueInput) (*model.Venue, error)
	Get(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, p model.PageParams, search string) (model.PageResult[*model.Venue], error)
	Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
}

type venueService struct {
	repo repository.VenueRepository
}

func NewVenueService(repo repository.VenueRepository) VenueService {
	return &venueService{repo: repo}
}

// clean trims input and applies the business validation rules.
func cleanVenue(in model.VenueInput) (*model.Venue, error) {
	name := strings.TrimSpace(in.Name)
	address := strings.TrimSpace(in.Address)
	switch {
	case name == "":
		return nil, apperr.Validation("name is required")
	case address == "":
		return nil, apperr.Validation("address is required")
	case in.MaxCapacity <= 0:
		return nil, apperr.Validation("max_capacity must be greater than 0")
	}
	return &model.Venue{Name: name, Address: address, MaxCapacity: in.MaxCapacity}, nil
}

func (s *venueService) Create(ctx context.Context, in model.VenueInput) (*model.Venue, error) {
	v, err := cleanVenue(in)
	if err != nil {
		return nil, err
	}
	exists, err := s.repo.ExistsByName(ctx, v.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.Duplicate("a venue named %q already exists", v.Name)
	}
	return s.repo.Create(ctx, v)
}

func (s *venueService) Get(ctx context.Context, id int) (*model.Venue, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *venueService) List(ctx context.Context, p model.PageParams, search string) (model.PageResult[*model.Venue], error) {
	rows, total, err := s.repo.List(ctx, p, strings.TrimSpace(search))
	if err != nil {
		return model.PageResult[*model.Venue]{}, err
	}
	return model.NewPageResult(rows, p, total), nil
}

func (s *venueService) Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error) {
	v, err := cleanVenue(in)
	if err != nil {
		return nil, err
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	exists, err := s.repo.ExistsByName(ctx, v.Name, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.Duplicate("a venue named %q already exists", v.Name)
	}
	// Business rule: never shrink a venue below an event already planned in it.
	maxPlanned, err := s.repo.MaxEventCapacity(ctx, id)
	if err != nil {
		return nil, err
	}
	if v.MaxCapacity < maxPlanned {
		return nil, apperr.Conflict(
			"max_capacity %d is below the capacity (%d) of an existing event at this venue",
			v.MaxCapacity, maxPlanned)
	}
	return s.repo.Update(ctx, id, v)
}

func (s *venueService) Delete(ctx context.Context, id int) error {
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return err
	}
	n, err := s.repo.CountEvents(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("venue %d still has %d event(s); delete or move them first", id, n)
	}
	return s.repo.Delete(ctx, id)
}
