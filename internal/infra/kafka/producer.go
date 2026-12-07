package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type Producer struct {
	client  *kgo.Client
	metrics publishMetrics
}

type publishMetrics interface {
	RecordPublishDuration(ctx context.Context, destination string, duration time.Duration)
}

func NewProducerClient(
	brokers []string,
	meterProvider metric.MeterProvider,
	tracerProvider trace.TracerProvider,
	metrics publishMetrics,
) (*Producer, error) {
	kafkaTracer := kotel.NewTracer(
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
		kotel.TracerProvider(tracerProvider),
	)
	kafkaMeter := kotel.NewMeter(
		kotel.MeterProvider(meterProvider),
	)

	kotelService := kotel.NewKotel(
		kotel.WithTracer(kafkaTracer),
		kotel.WithMeter(kafkaMeter),
	)

	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.WithHooks(kotelService.Hooks()...),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka producer: %w", err)
	}

	return &Producer{
		client:  client,
		metrics: metrics,
	}, nil
}

func (p *Producer) Produce(ctx context.Context, record *kgo.Record) error {
	startedAt := time.Now()
	defer func() {
		p.metrics.RecordPublishDuration(ctx, record.Topic, time.Since(startedAt))
	}()

	if err := p.client.ProduceSync(ctx, record).FirstErr(); err != nil {
		return err
	}

	return nil
}

func (p *Producer) Close() {
	p.client.Close()
}
