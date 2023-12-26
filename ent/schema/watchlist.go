package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
)

// Watchlist holds the schema definition for the Watchlist entity.
type Watchlist struct {
	ent.Schema
}

func (Watchlist) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.QueryField(),
		//entgql.Mutations(entgql.MutationCreate()),
	}
}

// Fields of the Watchlist.
func (Watchlist) Fields() []ent.Field {
	return nil
}

// Edges of the Watchlist.
func (Watchlist) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("watchlist").
			Unique().
			Required(),
		edge.To("movies", Movie.Type),
	}
}
