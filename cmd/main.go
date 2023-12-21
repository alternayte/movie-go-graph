package main

import (
	"context"
	"database/sql"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"log"
	movie_go_graph "movie-go-graph"
	"movie-go-graph/ent"
	"movie-go-graph/ent/migrate"
	"net/http"
	"os"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		//log.Warn().Msg("No .env file found")
		//log.Fatalf("Failed to load the env vars: %v", err)
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	host := os.Getenv("HOST")

	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=movie_graph password=%s sslmode=disable", dbHost, dbPort, dbUser, dbPassword)
	client := Open(dsn)

	if err := client.Schema.Create(
		context.Background(),
		migrate.WithGlobalUniqueID(true),
	); err != nil {
		log.Fatal("opening ent client", err)
	}

	// Configure the server and start listening on :8081.
	srv := handler.NewDefaultServer(movie_go_graph.NewSchema(client))
	http.Handle("/",
		playground.Handler("MGraph", "/query"),
	)
	http.Handle("/query", srv)
	log.Println("listening on :8081")
	if err := http.ListenAndServe(fmt.Sprintf("%s:8081", host), nil); err != nil {
		log.Fatal("http server terminated", err)
	}
}

// Open new connection
func Open(databaseUrl string) *ent.Client {
	db, err := sql.Open("pgx", databaseUrl)
	if err != nil {
		log.Fatal(err)
	}

	// Create an ent.Driver from `db`.
	drv := entsql.OpenDB(dialect.Postgres, db)
	return ent.NewClient(ent.Driver(drv))
}
