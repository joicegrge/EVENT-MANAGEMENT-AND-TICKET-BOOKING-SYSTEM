package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Attendee holds the schema definition for the Attendee entity.
type Attendee struct {
	ent.Schema
}

func (Attendee) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(100),
		// UNIQUE in the database => duplicate registration is rejected.
		field.String("email").NotEmpty().MaxLen(255).Match(emailPattern).Unique(),
		field.String("phone").NotEmpty().MaxLen(20),
		field.Time("registered_at").Default(time.Now).Immutable(),
	}
}

func (Attendee) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("bookings", Booking.Type),
	}
}
