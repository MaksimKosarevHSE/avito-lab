package tripevents

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
)

type PublishResult string

const (
	PublishResultOK    PublishResult = "ok"
	PublishResultError PublishResult = "error"
)

type Publisher struct {
	producer         recordProducer
	topic            string
	messagingMetrics messagingMetrics
}

func NewPublisher(recordProducer recordProducer, topic string, messagingMetrics messagingMetrics) *Publisher {
	return &Publisher{
		producer:         recordProducer,
		topic:            topic,
		messagingMetrics: messagingMetrics,
	}
}

func (p *Publisher) PublishTripCompleted(ctx context.Context, value trip.Trip) error {
	event, err := NewTripCompletedEvent(value, uuid.New(), time.Now().UTC())
	if err != nil {
		p.messagingMetrics.AddEventPublished(ctx, EventTypeTripCompleted, PublishResultError)
		return err
	}

	body, err := json.Marshal(event)
	if err != nil {
		p.messagingMetrics.AddEventPublished(ctx, event.EventType, PublishResultError)
		return err
	}

	record := &kgo.Record{
		Topic: p.topic,
		Key:   []byte(event.TripID.String()),
		Value: body,
		Headers: []kgo.RecordHeader{
			{
				Key:   "event_type",
				Value: []byte(event.EventType),
			},
			{
				Key:   "event_id",
				Value: []byte(event.EventID.String()),
			},
			{
				Key:   "content-type",
				Value: []byte("application/json"),
			},
		},
	}

	result := PublishResultOK

	err = p.producer.Produce(ctx, record)
	if err != nil {
		result = PublishResultError
	}

	p.messagingMetrics.AddEventPublished(ctx, event.EventType, result)
	return err
}
