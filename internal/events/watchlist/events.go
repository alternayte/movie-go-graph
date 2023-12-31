package watchlist_events

import (
	"fmt"
	"movie-go-graph/ent"
	"movie-go-graph/internal/events"
	"strconv"
)

type watchlistEventData struct {
	Id         int  `json:"id"`
	User       user `json:"user"`
	MovieCount int  `json:"movieCount"`
}
type user struct {
	Id string `json:"id"`
}

func (e *watchlistEventData) version() string {
	return "0.0.2"
}

func WatchlistCreatedEvent(item *ent.Watchlist) events.OutboxMessage {
	eventType := "WatchlistCreatedEvent"
	payload := watchlistEventData{
		Id:         item.ID,
		User:       user{Id: item.Edges.User.EntityId},
		MovieCount: len(item.Edges.Movies),
	}
	envelope := events.EventEnvelope{
		Payload:   payload,
		EventType: eventType,
	}
	return events.New(
		strconv.Itoa(item.ID),
		fmt.Sprintf("db.Watchlist.%s", payload.version()),
		envelope,
	)
}

func WatchlistUpdatedEvent(item *ent.Watchlist, count int) events.OutboxMessage {
	eventType := "WatchlistUpdatedEvent"
	payload := watchlistEventData{
		Id:         item.ID,
		User:       user{Id: item.Edges.User.EntityId},
		MovieCount: count,
	}
	envelope := events.EventEnvelope{
		Payload:   payload,
		EventType: eventType,
	}
	return events.New(
		strconv.Itoa(item.ID),
		fmt.Sprintf("db.Watchlist.%s", payload.version()),
		envelope,
	)
}
