package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Booking holds the schema definition for the Booking entity.
// It is the join between Attendee and Event (many-to-many with its own data).
type Booking struct {
	ent.Schema
}

func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("num_tickets").Positive(),
		field.Time("booking_date").Default(time.Now).Immutable(),
		field.Enum("status").
			Values("confirmed", "cancelled").
			Default("confirmed"),
		field.Int("attendee_id"),
		field.Int("event_id"),
	}
}

func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).
			Ref("bookings").
			Field("attendee_id").
			Unique().
			Required(),
		edge.From("event", Event.Type).
			Ref("bookings").
			Field("event_id").
			Unique().
			Required(),
	}
}

func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("attendee_id"),
		index.Fields("event_id"),
		index.Fields("status"),
	}
}

func (Booking) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Checks: map[string]string{
				"bookings_num_tickets_positive": "num_tickets > 0",
			},
		},
	}
}
