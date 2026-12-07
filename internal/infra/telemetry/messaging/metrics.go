package messaging

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/MaksimKosarevHSE/avito-lab/internal/consumer/tripcommands"
	"github.com/MaksimKosarevHSE/avito-lab/internal/producer/tripevents"
)

type MessagingMetrics struct {
	commandsConsumed metric.Int64Counter
	publishDuration  metric.Float64Histogram
	published        metric.Int64Counter
}

func NewMessagingMetrics(meter metric.Meter) (*MessagingMetrics, error) {
	if meter == nil {
		return nil, errors.New("meter must not be nil")
	}

	commandConsumed, err := meter.Int64Counter(
		"tripgo.commands.consumed",
		metric.WithUnit("{command}"),
	)
	if err != nil {
		return nil, err
	}

	publishDuration, err := meter.Float64Histogram("messaging.publish.duration",
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(
			0.005,
			0.01,
			0.025,
			0.05,
			0.075,
			0.1,
			0.25,
			0.5,
			0.75,
			1,
			2.5,
			5,
			7.5,
			10,
		),
	)
	if err != nil {
		return nil, err
	}

	published, err := meter.Int64Counter("tripgo.events.published",
		metric.WithUnit("{event}"),
	)
	if err != nil {
		return nil, err
	}

	return &MessagingMetrics{
		commandsConsumed: commandConsumed,
		publishDuration:  publishDuration,
		published:        published,
	}, nil
}

func (m *MessagingMetrics) AddCommandsConsumed(ctx context.Context, result tripcommands.ProcessResult) {
	m.commandsConsumed.Add(ctx, 1, metric.WithAttributes(
		attribute.String("result", string(result)),
	))
}

func (m *MessagingMetrics) AddEventPublished(ctx context.Context, eventType string, result tripevents.PublishResult) {
	m.published.Add(ctx, 1, metric.WithAttributes(
		attribute.String("event_type", eventType),
		attribute.String("result", string(result)),
	))
}

func (m *MessagingMetrics) RecordPublishDuration(ctx context.Context, destination string, duration time.Duration) {
	m.publishDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(
		attribute.String("messaging.destination.name", destination),
	))
}
