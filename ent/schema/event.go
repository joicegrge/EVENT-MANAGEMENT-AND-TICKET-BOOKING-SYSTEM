package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// timeOfDay matches 24h "HH:MM", e.g. 09:30 or 18:00.
var timeOfDay = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Event holds the schema definition for the Event entity.
type Event struct {
	ent.Schema
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(200),
		field.Text("description").Optional(),
		// Stored as a plain SQL DATE (no time part).
		field.Time("event_date").
			SchemaType(map[string]string{dialect.Postgres: "date"}),
		// "HH:MM" strings: zero-padded, so string comparison == time comparison.
		field.String("start_time").Match(timeOfDay).MaxLen(5),
		field.String("end_time").Match(timeOfDay).MaxLen(5),
		field.Int("total_capacity").Positive(),
		field.Int("available_tickets").NonNegative(),
		field.Enum("status").
			Values("upcoming", "ongoing", "completed", "cancelled").
			Default("upcoming"),
		// Foreign key column, exposed as a field so we can filter on it.
		field.Int("venue_id"),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		// Many events -> one venue (required).
		edge.From("venue", Venue.Type).
			Ref("events").
			Field("venue_id").
			Unique().
			Required(),
		// One event -> many bookings.
		edge.To("bookings", Booking.Type),
	}
}

func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("event_date"),
		index.Fields("status"),
		index.Fields("name"),
		index.Fields("venue_id"),
	}
}

func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Checks: map[string]string{
				"events_total_capacity_positive": "total_capacity > 0",
				"events_available_within_total":  "available_tickets >= 0 AND available_tickets <= total_capacity",
				"events_end_after_start":         "end_time > start_time",
			},
		},
	}
}
