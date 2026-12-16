package tripcommands

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/trace"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

func TestConsumerSendsBrokenRecordToDLQAndContinuesPartition(t *testing.T) {
	validBody, err := json.Marshal(validCommand())
	require.NoError(t, err)

	var commandFields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(validBody, &commandFields))
	price := commandFields["price"]
	delete(commandFields, "price")
	missingPriceBody, err := json.Marshal(commandFields)
	require.NoError(t, err)

	commandFields["price"] = price
	commandFields["start_point"] = json.RawMessage("{}")
	emptyStartBody, err := json.Marshal(commandFields)
	require.NoError(t, err)

	tests := []struct {
		name         string
		body         []byte
		reason       string
		errorMessage string
	}{
		{name: "invalid JSON", body: []byte("not json"), reason: dlqReasonDecode},
		{name: "missing price", body: missingPriceBody, reason: dlqReasonProcessing, errorMessage: "price is required"},
		{name: "empty start_point", body: emptyStartBody, reason: dlqReasonProcessing, errorMessage: "start_point.latitude is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			producer := &recordingDLQProducer{}
			creator := &recordingTripCreator{}
			handler := NewHandler(creator, &commandRepositoryStub{}, directTxManager{})
			metrics := &recordingConsumerMetrics{}
			consumer := NewConsumer(
				noopKafkaConsumer{},
				handler,
				NewDLQPublisher(producer, "trip.commands.v1.dlq"),
				slog.New(slog.DiscardHandler),
				metrics,
			)
			broken := &kgo.Record{
				Topic:     "trip.commands.v1",
				Partition: 2,
				Offset:    10,
				Key:       []byte("driver-id"),
				Value:     tt.body,
				Headers:   []kgo.RecordHeader{{Key: "traceparent", Value: []byte("trace")}},
			}
			valid := &kgo.Record{
				Topic:     "trip.commands.v1",
				Partition: 2,
				Offset:    11,
				Value:     validBody,
			}

			result := consumer.processPartition(t.Context(), kgo.FetchTopicPartition{
				Topic: "trip.commands.v1",
				FetchPartition: kgo.FetchPartition{
					Partition: 2,
					Records:   []*kgo.Record{broken, valid},
				},
			})

			assert.Same(t, valid, result.recordToCommit)
			assert.Nil(t, result.recordToRetry)
			assert.Equal(t, 1, creator.calls)
			assert.Equal(t, []ProcessResult{ProcessResultDLQ, ProcessResultOK}, metrics.results)
			require.Len(t, producer.records, 1)

			dlqRecord := producer.records[0]
			assert.Equal(t, "trip.commands.v1.dlq", dlqRecord.Topic)
			assert.Equal(t, broken.Key, dlqRecord.Key)
			assert.Equal(t, broken.Value, dlqRecord.Value)
			headers := recordHeadersByName(dlqRecord)
			assert.Equal(t, "trace", headers["traceparent"])
			assert.Equal(t, tt.reason, headers["dlq.reason"])
			assert.NotEmpty(t, headers["dlq.error"])
			if tt.errorMessage != "" {
				assert.Equal(t, tt.errorMessage, headers["dlq.error"])
			}
			assert.Equal(t, broken.Topic, headers["dlq.original_topic"])
			assert.Equal(t, strconv.Itoa(int(broken.Partition)), headers["dlq.original_partition"])
			assert.Equal(t, strconv.FormatInt(broken.Offset, 10), headers["dlq.original_offset"])
			_, err := time.Parse(time.RFC3339Nano, headers["dlq.occurred_at"])
			require.NoError(t, err)
		})
	}
}

type noopKafkaConsumer struct{}

func (noopKafkaConsumer) Poll(context.Context, int) kgo.Fetches {
	return nil
}

func (noopKafkaConsumer) Commit(context.Context, ...*kgo.Record) error {
	return nil
}

func (noopKafkaConsumer) ResetOffsets(...*kgo.Record) {}

func (noopKafkaConsumer) AllowRebalance() {}

func (noopKafkaConsumer) ProcessSpan(*kgo.Record) (context.Context, trace.Span) {
	return tracenoop.NewTracerProvider().Tracer("test").Start(context.Background(), "consume")
}

type recordingDLQProducer struct {
	records []*kgo.Record
}

func (p *recordingDLQProducer) Produce(_ context.Context, record *kgo.Record) error {
	p.records = append(p.records, record)
	return nil
}

type recordingConsumerMetrics struct {
	results []ProcessResult
}

func (m *recordingConsumerMetrics) AddCommandsConsumed(_ context.Context, result ProcessResult) {
	m.results = append(m.results, result)
}

func recordHeadersByName(record *kgo.Record) map[string]string {
	headers := make(map[string]string, len(record.Headers))
	for _, header := range record.Headers {
		headers[header.Key] = string(header.Value)
	}
	return headers
}
