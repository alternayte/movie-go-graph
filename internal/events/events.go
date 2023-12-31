package events

import (
	"context"
	"encoding/json"
	"fmt"
	"movie-go-graph/ent"
)

type OutboxMessage interface {
	GetAggregateID() string
	GetAggregateType() string
	GetType() string
	GetPayload() *[]byte
}

type event struct {
	AggregateId   string
	AggregateType string
	EventType     string
	Payload       *[]byte
}

type Dispatcher struct {
	client *ent.Tx
	events []OutboxMessage
}

func NewDispatcher(client *ent.Tx) *Dispatcher {
	return &Dispatcher{
		client: client,
		events: []OutboxMessage{},
	}
}

func (d *Dispatcher) AddEvent(event OutboxMessage) {
	d.events = append(d.events, event)
}

func (d *Dispatcher) AddEvents(events []OutboxMessage) {
	d.events = append(d.events, events...)
}

func (d *Dispatcher) Dispatch(ctx context.Context) error {
	d.client.Outbox.MapCreateBulk(d.events, func(c *ent.OutboxCreate, i int) {
		c.SetAggregateid(d.events[i].GetAggregateID())
		c.SetAggregatetype(d.events[i].GetAggregateType())
		c.SetType(d.events[i].GetType())
		c.SetPayload(*d.events[i].GetPayload())
	}).SaveX(ctx)

	fmt.Println("dispatching")
	fmt.Println(string(*d.events[0].GetPayload()))
	return nil
}

func New(aggregateId string, aggregateType string, envelope EventEnvelope) OutboxMessage {
	var d *[]byte
	if data, err := json.Marshal(envelope.Payload); err != nil {
		panic(err)
	} else {
		d = &data
	}
	return &event{
		AggregateId:   aggregateId,
		AggregateType: aggregateType,
		EventType:     envelope.EventType,
		Payload:       d,
	}

}

func (e *event) GetAggregateID() string {
	return e.AggregateId
}

func (e *event) GetAggregateType() string {
	return e.AggregateType
}

func (e *event) GetType() string {
	return e.EventType
}

func (e *event) GetPayload() *[]byte {
	return e.Payload
}

type EventEnvelope struct {
	Payload   interface{} `json:"payload"`
	EventType string      `json:"eventType"`
}
