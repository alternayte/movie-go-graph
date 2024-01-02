package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Movie holds the schema definition for the Movie entity.
type Movie struct {
	ent.Schema
}

func (Movie) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.QueryField(),
		//entgql.Mutations(entgql.MutationCreate()),
	}
}

// Fields of the Movie.
func (Movie) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("entityId").Unique().Immutable(),
		field.Bool("adult"),
		field.String("backdrop").Annotations(
			entgql.Skip(entgql.SkipWhereInput)),
		field.String("original_language"),
		field.String("original_title"),
		field.String("overview"),
		field.Float("popularity"),
		field.String("poster"),
		field.String("release_date").Annotations(
			entgql.OrderField("RELEASE_DATE")),
		field.Int("runtime"),
		field.String("status"),
		field.String("tagline"),
		field.String("title"),
		field.Float("vote_average"),
		field.Int("vote_count"),
	}
}

// Edges of the Movie.
func (Movie) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("watchlists", Watchlist.Type).
			Ref("movies"),
		edge.To("similar", Movie.Type).Annotations(
			entgql.Skip(entgql.SkipType)),
	}
}
