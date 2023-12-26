package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/validator"
	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
	"log"
	movie_go_graph "movie-go-graph"
	"movie-go-graph/ent"
	"movie-go-graph/ent/migrate"
	"movie-go-graph/ent/movie"
	"movie-go-graph/internal/api/tmdb"
	"movie-go-graph/internal/auth"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		//log.Warn().Msg("No .env file found")
		//log.Fatalf("Failed to load the env vars: %v", err)
	}
	router := chi.NewRouter()
	router.Use(auth.Middleware())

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

	//go getMovies(context.Background(), client)
	//go fetchMovies(context.Background(), client)

	// Configure the server and start listening on :8081.
	srv := handler.NewDefaultServer(movie_go_graph.NewSchema(client))
	router.Handle("/",
		playground.Handler("MGraph", "/query"),
	)

	router.Handle("/me", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(jwtmiddleware.ContextKey{}).(*validator.ValidatedClaims)
		if !ok {
			// return bad request
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		resp, err := json.Marshal(claims)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(resp)

	}))

	router.Handle("/query", srv)
	log.Println("listening on :8081")
	if err := http.ListenAndServe(fmt.Sprintf("%s:8081", host), router); err != nil {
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

// background function that calls  https://api.themoviedb.org/3 and returns the result
func getMovies(ctx context.Context, client *ent.Client) {
	movieClient := tmdb.NewClient(os.Getenv("TMDB_API_KEY"))
	movies, err := movieClient.MovieChanges()
	if err != nil {
		fmt.Printf("error getting movies %v", err)
		return
	}
	for _, m := range movies {
		mv, err := movieClient.GetMovie(m.Id)
		if err != nil {
			fmt.Printf("error getting movie %v", err)
			return
		}
		_, err = client.Movie.Create().
			SetEntityId(mv.Id).
			SetAdult(mv.Adult).
			SetBackdrop(mv.BackdropPath).
			SetOriginalTitle(mv.OriginalTitle).
			SetOriginalLanguage(mv.OriginalLanguage).
			SetOverview(mv.Overview).
			SetPopularity(mv.Popularity).
			SetPoster(mv.PosterPath).
			SetReleaseDate(mv.ReleaseDate).
			SetRuntime(mv.Runtime).
			SetStatus(mv.Status).
			SetTagline(mv.Tagline).
			SetTitle(mv.Title).
			SetVoteCount(mv.VoteCount).
			SetVoteAverage(mv.VoteAverage).
			OnConflictColumns(movie.FieldEntityId).
			UpdateNewValues().
			ID(ctx)
		if err != nil {
			fmt.Printf("error creating movie %v", err)
			return
		}
	}

	//c := cron.New()
	//_, err := c.AddFunc("@daily", func() {
	//
	//})
	//if err != nil {
	//	return
	//}
	//c.Start()

}

func fetchMovies(ctx context.Context, client *ent.Client) {
	// fetch a page every 5 minutes

	pageMeta := client.Meta.Query().FirstX(ctx)
	if pageMeta == nil {
		pageMeta = client.Meta.Create().
			SetLastPage(0).
			SetLastUpdated(time.Now().UTC()).
			SaveX(ctx)
	}
	page := pageMeta.LastPage
	c := cron.New()
	_, err := c.AddFunc("@every 1m", func() {
		page++
		movieClient := tmdb.NewClient(os.Getenv("TMDB_API_KEY"))
		movies, err := movieClient.FetchMovies(page)
		if err != nil {
			fmt.Printf("error getting movies %v", err)
			return
		}
		for _, m := range movies.Results {
			_, err = client.Movie.Create().
				SetEntityId(m.Id).
				SetAdult(m.Adult).
				SetBackdrop(m.BackdropPath).
				SetOriginalTitle(m.OriginalTitle).
				SetOriginalLanguage(m.OriginalLanguage).
				SetOverview(m.Overview).
				SetPopularity(m.Popularity).
				SetPoster(m.PosterPath).
				SetReleaseDate(m.ReleaseDate).
				SetRuntime(m.Runtime).
				SetStatus(m.Status).
				SetTagline(m.Tagline).
				SetTitle(m.Title).
				SetVoteCount(m.VoteCount).
				SetVoteAverage(m.VoteAverage).
				OnConflictColumns(movie.FieldEntityId).
				UpdateNewValues().
				ID(ctx)
			if err != nil {
				fmt.Printf("error creating movie %v", err)
				return
			}
		}
		client.Meta.UpdateOneID(1).SetLastPage(page).ExecX(ctx)
	})
	if err != nil {
		return
	}
	c.Start()
}
