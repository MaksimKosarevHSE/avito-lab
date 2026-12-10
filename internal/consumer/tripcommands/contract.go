package tripcommands

import (
	"context"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/trace"

	"github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

type tripCreator interface {
	Create(context.Context, create.CreateInput) (create.CreateResult, error)
}

type txManager interface {
	Do(context.Context, func(context.Context) error) error
}

type processedCommandRepository interface {
	Find(context.Context, uuid.UUID) (uuid.UUID, bool, error)
	Create(context.Context, uuid.UUID, uuid.UUID) error
}

type kafkaConsumer interface {
	Poll(context.Context, int) kgo.Fetches
	Commit(context.Context, ...*kgo.Record) error
	ResetOffsets(...*kgo.Record)
	AllowRebalance()
	ProcessSpan(*kgo.Record) (context.Context, trace.Span)
}

type commandHandler interface {
	Handle(context.Context, createTripCommand) (HandleResult, error)
}

type deadLetterPublisher interface {
	Publish(context.Context, *kgo.Record, string, error) error
}

type recordProducer interface {
	Produce(context.Context, *kgo.Record) error
}

type messagingMetrics interface {
	AddCommandsConsumed(ctx context.Context, result ProcessResult)
}
