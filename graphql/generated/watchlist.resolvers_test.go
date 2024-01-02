package generated

import (
	"context"
	_ "github.com/mattn/go-sqlite3"
	"movie-go-graph/generated/ent/enttest"
	"testing"
)

func Test_Get_Watchlist(t *testing.T) {

	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	resolver := Resolver{client: client}

	ctx := context.WithValue(context.Background(), "userId", "test-user-id")

	u := client.User.Create().
		SetEntityId("test-user-id").
		SetEmail("test-user-email").
		SetEmailVerified(true).
		SaveX(ctx)

	_ = client.Watchlist.Create().
		SetUser(u).
		SaveX(ctx)

	watchlist, err := resolver.Query().Watchlist(ctx)
	if err != nil {
		t.Fatalf("failed calling `Watchlist`: %v", err)
	}

	if watchlist == nil {
		t.Fatalf("nil watchlist returned")
	}
}

func Test_Get_Watchlist_Without_User_Context(t *testing.T) {

	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	resolver := Resolver{client: client}

	ctx := context.Background()

	watchlist, err := resolver.Query().Watchlist(ctx)
	if err != nil {
		t.Fatalf("failed calling `Watchlist`: %v", err)
	}

	if watchlist != nil {
		t.Fatalf("watchlist returned")
	}
}
