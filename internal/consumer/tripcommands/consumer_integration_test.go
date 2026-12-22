//go:build integration

package tripcommands_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redpanda"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	tracenoop "go.opentelemetry.io/otel/trace/noop"

	"github.com/MaksimKosarevHSE/avito-lab/internal/consumer/tripcommands"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/kafka"
	processedcommandrepo "github.com/MaksimKosarevHSE/avito-lab/internal/repository/postgres/processedcommand"
	triprepo "github.com/MaksimKosarevHSE/avito-lab/internal/repository/postgres/trip"
	"github.com/MaksimKosarevHSE/avito-lab/internal/testkit"
	tripcreate "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

const redpandaImage = "docker.redpanda.com/redpandadata/redpanda:v25.2.4"

func TestConsumerCreatesTripFromKafkaCommand(t *testing.T) {
	broker, err := redpanda.Run(t.Context(), redpandaImage)
	require.NoError(t, err)
	testcontainers.CleanupContainer(t, broker)

	seedBroker, err := broker.KafkaSeedBroker(t.Context())
	require.NoError(t, err)
	adminClient, err := kgo.NewClient(kgo.SeedBrokers(seedBroker))
	require.NoError(t, err)
	t.Cleanup(adminClient.Close)
	createdTopics, err := kadm.NewClient(adminClient).CreateTopics(
		t.Context(),
		3,
		1,
		nil,
		"trip.commands.v1",
		"trip.commands.v1.dlq",
		"trip.events.v1",
	)
	require.NoError(t, err)
	require.NoError(t, createdTopics.Error())

	postgres := testkit.NewPostgres(t)
	metrics := noopMessagingMetrics{}
	meterProvider := metricnoop.NewMeterProvider()
	tracerProvider := tracenoop.NewTracerProvider()

	producer, err := kafka.NewProducerClient(
		[]string{seedBroker},
		meterProvider,
		tracerProvider,
		metrics,
	)
	require.NoError(t, err)
	t.Cleanup(producer.Close)

	kafkaConsumer, err := kafka.NewConsumerClient(
		[]string{seedBroker},
		"trip.commands.v1",
		"trip-service-test",
		meterProvider,
		tracerProvider,
	)
	require.NoError(t, err)
	t.Cleanup(kafkaConsumer.Close)

	tripRepository := triprepo.New(postgres.Database)
	createService := tripcreate.NewService(postgres.TxManager, tripRepository, 24*time.Hour)
	commandRepository := processedcommandrepo.New(postgres.Database)
	commandHandler := tripcommands.NewHandler(createService, commandRepository, postgres.TxManager)
	dlqPublisher := tripcommands.NewDLQPublisher(producer, "trip.commands.v1.dlq")
	consumer := tripcommands.NewConsumer(
		kafkaConsumer,
		commandHandler,
		dlqPublisher,
		slog.New(slog.DiscardHandler),
		metrics,
	)

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		consumer.Run(consumerCtx)
	}()
	defer func() {
		cancelConsumer()
		select {
		case <-consumerDone:
		case <-time.After(5 * time.Second):
			t.Error("consumer did not stop")
		}
	}()

	commandID := uuid.New()
	driverID := uuid.New()
	commandBody, err := json.Marshal(map[string]any{
		"command_id": commandID,
		"user_id":    uuid.New(),
		"driver_id":  driverID,
		"start_point": map[string]float64{
			"latitude":  55.75,
			"longitude": 37.62,
		},
		"end_point": map[string]float64{
			"latitude":  55.80,
			"longitude": 37.70,
		},
		"price":     1000,
		"issued_at": time.Now().UTC(),
	})
	require.NoError(t, err)

	publishCtx, cancelPublish := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelPublish()
	require.NoError(t, producer.Produce(publishCtx, &kgo.Record{
		Topic: "trip.commands.v1",
		Key:   []byte(driverID.String()),
		Value: commandBody,
	}))

	require.Eventually(t, func() bool {
		var tripCount int
		var commandCount int
		err := postgres.Pool.QueryRow(
			t.Context(),
			`SELECT
				(SELECT count(*) FROM trips WHERE driver_id = $1),
				(SELECT count(*) FROM processed_commands WHERE command_id = $2)`,
			driverID,
			commandID,
		).Scan(&tripCount, &commandCount)

		return err == nil && tripCount == 1 && commandCount == 1
	}, 20*time.Second, 100*time.Millisecond)
}

type noopMessagingMetrics struct{}

func (noopMessagingMetrics) AddCommandsConsumed(context.Context, tripcommands.ProcessResult) {}

func (noopMessagingMetrics) RecordPublishDuration(context.Context, string, time.Duration) {}
