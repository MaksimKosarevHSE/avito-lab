package kafka

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type Consumer struct {
	client *kgo.Client
	tracer *kotel.Tracer
}

func NewConsumerClient(
	brokers []string,
	commandsTopic string,
	consumerGroup string,
	meterProvider metric.MeterProvider,
	tracerProvider trace.TracerProvider,
) (*Consumer, error) {
	kafkaTracer := kotel.NewTracer(
		kotel.TracerPropagator(otel.GetTextMapPropagator()),
		kotel.TracerProvider(tracerProvider),
		kotel.ConsumerGroup(consumerGroup),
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
		kgo.ConsumerGroup(consumerGroup),
		kgo.ConsumeTopics(commandsTopic),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kafka consumer: %w", err)
	}

	return &Consumer{
		client: client,
		tracer: kafkaTracer,
	}, nil
}

func (c *Consumer) Poll(ctx context.Context, limit int) kgo.Fetches {
	return c.client.PollRecords(ctx, limit)
}

func (c *Consumer) Commit(ctx context.Context, records ...*kgo.Record) error {
	return c.client.CommitRecords(ctx, records...)
}

func (c *Consumer) AllowRebalance() {
	c.client.AllowRebalance()
}

func (c *Consumer) ProcessSpan(record *kgo.Record) (context.Context, trace.Span) {
	return c.tracer.WithProcessSpan(record)
}

func (c *Consumer) Close() {
	c.client.CloseAllowingRebalance()
}
