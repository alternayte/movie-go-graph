package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Watchlist holds the schema definition for the Watchlist entity.
type Watchlist struct {
	ent.Schema
}

//func (Watchlist) Hooks() []ent.Hook {
//	return []ent.Hook{
//		hook.On(
//			func(next ent.Mutator) ent.Mutator {
//				return hook.WatchlistFunc(func(ctx context.Context, m *gen.WatchlistMutation) (ent.Value, error) {
//					v, err := next.Mutate(ctx, m)
//					if err != nil {
//						return nil, err
//					}
//					tx, err := m.Tx()
//					tx.OnCommit(func(next gen.Committer) gen.Committer {
//						return gen.CommitFunc(func(ctx context.Context, tx *gen.Tx) error {
//							fmt.Printf("committing\n")
//							pp := tx.Watchlist.GetX(ctx, v.(*gen.Watchlist).ID)
//							fmt.Printf("pp: %+v\n", pp)
//							fmt.Printf("tx: %+v\n", v.(*gen.Watchlist).Events)
//							err := tx.Rollback()
//							if err != nil {
//								return fmt.Errorf("rollback: %w", err)
//							}
//							return fmt.Errorf("fail")
//						})
//					})
//					return v, nil
//				})
//			},
//			// Limit the hook only for these operations.
//			ent.OpCreate|ent.OpUpdateOne,
//		),
//	}
//}

func (Watchlist) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.QueryField(),
		//entgql.Mutations(entgql.MutationCreate()),
	}
}

// Fields of the Watchlist.
func (Watchlist) Fields() []ent.Field {
	return []ent.Field{
		field.Bool("is_public").Default(false),
	}
}

// Edges of the Watchlist.
func (Watchlist) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("watchlist").
			Unique().
			Required(),
		edge.To("movies", Movie.Type).Annotations(entgql.RelayConnection()),
	}
}
