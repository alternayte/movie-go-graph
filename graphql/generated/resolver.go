package generated

import (
	"github.com/99designs/gqlgen/graphql"
	"movie-go-graph/generated/ent"
	"movie-go-graph/internal/api/tmdb"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	client     *ent.Client
	tmdbClient *tmdb.Client
}

// NewSchema creates a graphql executable schema.
func NewSchema(client *ent.Client, tmdbClient *tmdb.Client) graphql.ExecutableSchema {
	return NewExecutableSchema(Config{
		Resolvers: &Resolver{client, tmdbClient},
	})
}
