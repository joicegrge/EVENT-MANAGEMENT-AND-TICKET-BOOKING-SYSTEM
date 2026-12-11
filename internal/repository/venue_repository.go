package repository

import (
	"context"
	"fmt"

	"eventbooking/ent"
	"eventbooking/ent/event"
	"eventbooking/ent/venue"
	"eventbooking/internal/apperr"
	"eventbooking/internal/model"
)

// VenueRepository is the contract the service layer depends on.
// Only this package knows that Ent exists.
type VenueRepository interface {
	Create(ctx context.Context, v *model.Venue) (*model.Venue, error)
	GetByID(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, p model.PageParams, search string) ([]*model.Venue, int, error)
	Update(ctx context.Context, id int, v *model.Venue) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
	ExistsByName(ctx context.Context, name string, excludeID int) (bool, error)
	CountEvents(ctx context.Context, id int) (int, error)
	MaxEventCapacity(ctx context.Context, id int) (int, error)
}

type venueRepository struct {
	client *ent.Client
}

func NewVenueRepository(client *ent.Client) VenueRepository {
	return &venueRepository{client: client}
}

func toVenue(e *ent.Venue) *model.Venue {
	return &model.Venue{ID: e.ID, Name: e.Name, Address: e.Address, MaxCapacity: e.MaxCapacity}
}

func (r *venueRepository) Create(ctx context.Context, v *model.Venue) (*model.Venue, error) {
	e, err := r.client.Venue.Create().
		SetName(v.Name).
		SetAddress(v.Address).
		SetMaxCapacity(v.MaxCapacity).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, apperr.Duplicate("a venue named %q already exists", v.Name)
		}
		return nil, fmt.Errorf("create venue: %w", err)
	}
	return toVenue(e), nil
}

func (r *venueRepository) GetByID(ctx context.Context, id int) (*model.Venue, error) {
	e, err := r.client.Venue.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperr.NotFound("venue with id %d not found", id)
		}
		return nil, fmt.Errorf("get venue: %w", err)
	}
	return toVenue(e), nil
}

func (r *venueRepository) List(ctx context.Context, p model.PageParams, search string) ([]*model.Venue, int, error) {
	q := r.client.Venue.Query()
	if search != "" {
		q = q.Where(venue.NameContainsFold(search))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count venues: %w", err)
	}
	rows, err := q.Order(ent.Asc(venue.FieldID)).
		Offset(p.Offset()).
		Limit(p.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list venues: %w", err)
	}
	out := make([]*model.Venue, 0, len(rows))
	for _, e := range rows {
		out = append(out, toVenue(e))
	}
	return out, total, nil
}

func (r *venueRepository) Update(ctx context.Context, id int, v *model.Venue) (*model.Venue, error) {
	e, err := r.client.Venue.UpdateOneID(id).
		SetName(v.Name).
		SetAddress(v.Address).
		SetMaxCapacity(v.MaxCapacity).
		Save(ctx)
	if err != nil {
		switch {
		case ent.IsNotFound(err):
			return nil, apperr.NotFound("venue with id %d not found", id)
		case ent.IsConstraintError(err):
			return nil, apperr.Duplicate("a venue named %q already exists", v.Name)
		}
		return nil, fmt.Errorf("update venue: %w", err)
	}
	return toVenue(e), nil
}

func (r *venueRepository) Delete(ctx context.Context, id int) error {
	if err := r.client.Venue.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return apperr.NotFound("venue with id %d not found", id)
		}
		return fmt.Errorf("delete venue: %w", err)
	}
	return nil
}

// ExistsByName is case-insensitive; excludeID lets an update ignore itself.
func (r *venueRepository) ExistsByName(ctx context.Context, name string, excludeID int) (bool, error) {
	ok, err := r.client.Venue.Query().
		Where(venue.NameEqualFold(name), venue.IDNEQ(excludeID)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check venue name: %w", err)
	}
	return ok, nil
}

func (r *venueRepository) CountEvents(ctx context.Context, id int) (int, error) {
	n, err := r.client.Event.Query().Where(event.VenueID(id)).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count venue events: %w", err)
	}
	return n, nil
}

// MaxEventCapacity returns the largest total_capacity among the venue's events (0 if none).
func (r *venueRepository) MaxEventCapacity(ctx context.Context, id int) (int, error) {
	e, err := r.client.Event.Query().
		Where(event.VenueID(id)).
		Order(ent.Desc(event.FieldTotalCapacity)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("max event capacity: %w", err)
	}
	return e.TotalCapacity, nil
}
