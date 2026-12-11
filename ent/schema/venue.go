package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Venue holds the schema definition for the Venue entity.
type Venue struct {
	ent.Schema
}

func (Venue) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(150).Unique(),
		field.String("address").NotEmpty().MaxLen(300),
		field.Int("max_capacity").Positive(),
	}
}

// Edges: one venue hosts many events (1:N).
func (Venue) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("events", Event.Type),
	}
}

// Annotations adds real SQL CHECK constraints (Ent's Positive() only runs in Go).
func (Venue) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Checks: map[string]string{
				"venues_max_capacity_positive": "max_capacity > 0",
			},
		},
	}
}
