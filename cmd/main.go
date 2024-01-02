package main

import (
	"context"
	"database/sql"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"
	"log"
	"movie-go-graph/generated/ent"
	"movie-go-graph/generated/ent/migrate"
	"movie-go-graph/generated/ent/movie"
	_ "movie-go-graph/generated/ent/runtime"
	"movie-go-graph/graphql/generated"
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
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(auth.Middleware())
	router.Use(auth.AuthContextMiddleware)

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	host := os.Getenv("HOST")

	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=movie_graph password=%s sslmode=disable", dbHost, dbPort, dbUser, dbPassword)
	client := Open(dsn)
	tmdbClient := tmdb.NewClient(os.Getenv("TMDB_API_KEY"))

	if err := client.Schema.Create(
		context.Background(),
		migrate.WithGlobalUniqueID(true),
	); err != nil {
		log.Fatal("opening ent client", err)
	}

	//go getMovies(context.Background(), client)
	//fetchMovies(context.Background(), client, tmdbClient)

	// Configure the server and start listening on :8081.
	srv := handler.NewDefaultServer(generated.NewSchema(client, tmdbClient))
	srv.Use(extension.FixedComplexityLimit(15))
	router.Handle("/",
		playground.Handler("MGraph", "/query"),
	)

	router.Handle("/me", auth.Handler(client))

	router.Handle("/query", srv)
	log.Println("listening on :8181")
	if err := http.ListenAndServe(fmt.Sprintf("%s:8181", host), router); err != nil {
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
}

func fetchMovies(ctx context.Context, client *ent.Client, tmdbClient *tmdb.Client) {

	c := cron.New(cron.WithChain(
		cron.Recover(cron.DefaultLogger),
		cron.SkipIfStillRunning(cron.DefaultLogger)))
	_, err := c.AddFunc("@every 1s", func() {
		pageMeta := client.Meta.Query().FirstX(ctx)
		if pageMeta == nil {
			pageMeta = client.Meta.Create().
				SetLastPage(0).
				SetLastUpdated(time.Now().UTC()).
				SetReleaseDateFrom(time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC)).
				SetReleaseDateTo(time.Date(1950, 6, 1, 1, 0, 0, 0, time.UTC)).
				SaveX(ctx)
		}
		page := pageMeta.LastPage
		dateFrom := pageMeta.ReleaseDateFrom
		dateTo := pageMeta.ReleaseDateTo
		page++

		movies, err := tmdbClient.FetchMovies(page, dateFrom, dateTo)
		fmt.Printf("fetched page %d of %d (from:%s - to:%s)\n", movies.Page, movies.TotalPages, dateFrom.Format(time.DateOnly), dateTo.Format(time.DateOnly))
		if err != nil {
			fmt.Printf("error getting movies %v", err)
			return
		}

		client.Movie.MapCreateBulk(movies.Results, func(create *ent.MovieCreate, i int) {
			create.SetEntityId(movies.Results[i].Id)
			create.SetTitle(movies.Results[i].Title)
			create.SetOverview(movies.Results[i].Overview)
			create.SetPoster(movies.Results[i].PosterPath)
			create.SetBackdrop(movies.Results[i].BackdropPath)
			create.SetReleaseDate(movies.Results[i].ReleaseDate)
			create.SetPopularity(movies.Results[i].Popularity)
			create.SetVoteAverage(movies.Results[i].VoteAverage)
			create.SetVoteCount(movies.Results[i].VoteCount)
			create.SetAdult(movies.Results[i].Adult)
			create.SetOriginalLanguage(movies.Results[i].OriginalLanguage)
			create.SetOriginalTitle(movies.Results[i].OriginalTitle)
			create.SetRuntime(movies.Results[i].Runtime)
			create.SetStatus(movies.Results[i].Status)
			create.SetTagline(movies.Results[i].Tagline)
		}).OnConflictColumns(movie.FieldEntityId).
			UpdateNewValues().
			ExecX(ctx)

		pageMeta.Update().
			SetLastPage(page).
			ExecX(ctx)

		if page >= int64(movies.TotalPages) {
			page = 0
			dateFrom = dateTo
			dateTo = dateTo.AddDate(0, 6, 0)
			pageMeta.Update().
				SetLastPage(page).
				SetReleaseDateFrom(dateFrom).
				SetReleaseDateTo(dateTo).
				ExecX(ctx)
		}
	})
	if err != nil {
		return
	}
	c.Start()
}
