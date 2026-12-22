package kafka

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kotel"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type Consumer struct {
	client        *kgo.Client
	admin         *kadm.Client
	tracer        *kotel.Tracer
	commandsTopic string
	consumerGroup string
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
		client:        client,
		admin:         kadm.NewClient(client),
		tracer:        kafkaTracer,
		commandsTopic: commandsTopic,
		consumerGroup: consumerGroup,
	}, nil
}

func (c *Consumer) Poll(ctx context.Context, limit int) kgo.Fetches {
	return c.client.PollRecords(ctx, limit)
}

func (c *Consumer) Commit(ctx context.Context, records ...*kgo.Record) error {
	return c.client.CommitRecords(ctx, records...)
}

func (c *Consumer) ResetOffsets(records ...*kgo.Record) {
	offsets := make(map[string]map[int32]kgo.EpochOffset)
	for _, record := range records {
		partitions := offsets[record.Topic]
		if partitions == nil {
			partitions = make(map[int32]kgo.EpochOffset)
			offsets[record.Topic] = partitions
		}

		partitions[record.Partition] = kgo.EpochOffset{
			Epoch:  -1,
			Offset: record.Offset,
		}
	}

	c.client.SetOffsets(offsets)
}

func (c *Consumer) AllowRebalance() {
	c.client.AllowRebalance()
}

func (c *Consumer) ProcessSpan(record *kgo.Record) (context.Context, trace.Span) {
	return c.tracer.WithProcessSpan(record)
}

func (c *Consumer) ConsumerLag(ctx context.Context) (int64, error) {
	lags, err := c.admin.Lag(ctx, c.consumerGroup)
	if err != nil {
		return 0, fmt.Errorf("get consumer group lag: %w", err)
	}
	if err := lags.Error(); err != nil {
		return 0, fmt.Errorf("get consumer group lag: %w", err)
	}

	groupLag, ok := lags[c.consumerGroup]
	if !ok {
		return 0, nil
	}

	return groupLag.Lag.TotalByTopic()[c.commandsTopic].Lag, nil
}

func (c *Consumer) Close() {
	c.client.CloseAllowingRebalance()
}
