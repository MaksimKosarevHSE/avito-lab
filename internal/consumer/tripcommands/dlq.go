package tripcommands

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

type DLQPublisher struct {
	producer recordProducer
	topic    string
}

func NewDLQPublisher(producer recordProducer, topic string) *DLQPublisher {
	return &DLQPublisher{
		producer: producer,
		topic:    topic,
	}
}

func (p *DLQPublisher) Publish(ctx context.Context, original *kgo.Record, reason string, processingErr error) error {
	record := &kgo.Record{
		Topic:   p.topic,
		Key:     original.Key,
		Value:   original.Value,
		Headers: slices.Clone(original.Headers),
	}

	record.Headers = append(
		record.Headers,
		kgo.RecordHeader{
			Key:   "dlq.reason",
			Value: []byte(reason),
		},
		kgo.RecordHeader{
			Key:   "dlq.error",
			Value: []byte(processingErr.Error()),
		},
		kgo.RecordHeader{
			Key:   "dlq.original_topic",
			Value: []byte(original.Topic),
		},
		kgo.RecordHeader{
			Key: "dlq.original_partition",
			Value: []byte(strconv.FormatInt(
				int64(original.Partition),
				10,
			)),
		},
		kgo.RecordHeader{
			Key: "dlq.original_offset",
			Value: []byte(strconv.FormatInt(
				original.Offset,
				10,
			)),
		},
		kgo.RecordHeader{
			Key: "dlq.occurred_at",
			Value: []byte(
				time.Now().UTC().Format(time.RFC3339Nano),
			),
		},
	)

	if err := p.producer.Produce(ctx, record); err != nil {
		return err
	}

	return nil
}
