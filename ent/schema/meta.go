package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Meta holds the schema definition for the Meta entity.
type Meta struct {
	ent.Schema
}

// Fields of the Meta.
func (Meta) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("lastPage"),
		field.Time("lastUpdated"),
	}
}

// Edges of the Meta.
func (Meta) Edges() []ent.Edge {
	return nil
}
