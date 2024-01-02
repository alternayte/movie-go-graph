package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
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
		field.Time("release_date_from").SchemaType(map[string]string{
			dialect.Postgres: "date",
		}),
		field.Time("release_date_to").SchemaType(map[string]string{
			dialect.Postgres: "date",
		}),
	}
}

// Edges of the Meta.
func (Meta) Edges() []ent.Edge {
	return nil
}
