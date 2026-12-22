package tripevents

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
)

func TestPublisherPublishesTripCompletedEvent(t *testing.T) {
	finishedAt := time.Now().UTC().Truncate(time.Microsecond)
	completedTrip := trip.Trip{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		DriverID:   uuid.New(),
		Price:      1500,
		StartedAt:  finishedAt.Add(-time.Hour),
		FinishedAt: &finishedAt,
	}
	producer := &recordingProducer{}
	metrics := &recordingMetrics{}
	publisher := NewPublisher(producer, "trip.events.v1", metrics)

	err := publisher.PublishTripCompleted(context.Background(), completedTrip)

	require.NoError(t, err)
	require.NotNil(t, producer.record)
	assert.Equal(t, "trip.events.v1", producer.record.Topic)
	assert.Equal(t, completedTrip.ID.String(), string(producer.record.Key))

	var event TripCompletedEvent
	require.NoError(t, json.Unmarshal(producer.record.Value, &event))
	assert.NotEqual(t, uuid.Nil, event.EventID)
	assert.Equal(t, EventTypeTripCompleted, event.EventType)
	assert.Equal(t, completedTrip.ID, event.TripID)
	assert.Equal(t, completedTrip.UserID, event.UserID)
	assert.Equal(t, completedTrip.DriverID, event.DriverID)
	assert.Equal(t, completedTrip.Price, event.Price)
	assert.Equal(t, completedTrip.StartedAt, event.StartedAt)
	assert.Equal(t, finishedAt, event.FinishedAt)
	assert.False(t, event.OccurredAt.IsZero())

	headers := recordHeaders(producer.record)
	assert.Equal(t, EventTypeTripCompleted, headers["event_type"])
	assert.Equal(t, event.EventID.String(), headers["event_id"])
	assert.Equal(t, "application/json", headers["content-type"])
	assert.Equal(t, []string{EventTypeTripCompleted}, metrics.eventTypes)
	assert.Equal(t, []PublishResult{PublishResultOK}, metrics.results)
}

func TestPublisherRecordsPublishError(t *testing.T) {
	publishErr := errors.New("broker unavailable")
	finishedAt := time.Now().UTC()
	producer := &recordingProducer{err: publishErr}
	metrics := &recordingMetrics{}
	publisher := NewPublisher(producer, "trip.events.v1", metrics)

	err := publisher.PublishTripCompleted(context.Background(), trip.Trip{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		DriverID:   uuid.New(),
		FinishedAt: &finishedAt,
	})

	require.ErrorIs(t, err, publishErr)
	assert.Equal(t, []string{EventTypeTripCompleted}, metrics.eventTypes)
	assert.Equal(t, []PublishResult{PublishResultError}, metrics.results)
}

type recordingProducer struct {
	record *kgo.Record
	err    error
}

func (p *recordingProducer) Produce(_ context.Context, record *kgo.Record) error {
	p.record = record
	return p.err
}

type recordingMetrics struct {
	eventTypes []string
	results    []PublishResult
}

func (m *recordingMetrics) AddEventPublished(_ context.Context, eventType string, result PublishResult) {
	m.eventTypes = append(m.eventTypes, eventType)
	m.results = append(m.results, result)
}

func recordHeaders(record *kgo.Record) map[string]string {
	headers := make(map[string]string, len(record.Headers))
	for _, header := range record.Headers {
		headers[header.Key] = string(header.Value)
	}
	return headers
}
