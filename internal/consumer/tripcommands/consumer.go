package tripcommands

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const maxPollRecords = 100

const (
	dlqReasonDecode     = "decode_error"
	dlqReasonProcessing = "processing_error"
)

type Consumer struct {
	client  kafkaConsumer
	handler commandHandler
	dlq     deadLetterPublisher
	logger  *slog.Logger
	metrics messagingMetrics
}

func NewConsumer(
	client kafkaConsumer,
	handler commandHandler,
	dlq deadLetterPublisher,
	logger *slog.Logger,
	metrics messagingMetrics,
) *Consumer {
	return &Consumer{
		client:  client,
		handler: handler,
		dlq:     dlq,
		logger:  logger,
		metrics: metrics,
	}
}

func (c *Consumer) Run(ctx context.Context) {
	c.logger.InfoContext(ctx, "trip commands consumer started")
	defer c.logger.Info("trip commands consumer stopped")

	for {
		fetches := c.client.Poll(ctx, maxPollRecords)
		if fetches.NumRecords() == 0 && ctx.Err() != nil {
			return
		}

		for _, fetchErr := range fetches.Errors() {
			c.logger.ErrorContext(
				ctx,
				"fetch Kafka records",
				"topic", fetchErr.Topic,
				"partition", fetchErr.Partition,
				"error", fetchErr.Err,
			)
		}

		if fetches.NumRecords() == 0 {
			continue
		}

		recordsToCommit := c.processPartitions(ctx, fetches)

		if len(recordsToCommit) != 0 {
			commitCtx, cancel := context.WithTimeout(
				context.WithoutCancel(ctx),
				5*time.Second,
			)

			if err := c.client.Commit(commitCtx, recordsToCommit...); err != nil {
				c.logger.ErrorContext(
					commitCtx,
					"commit Kafka offsets",
					"error", err,
				)
			}
			cancel()
		}

		c.client.AllowRebalance()

		if ctx.Err() != nil {
			return
		}
	}
}

func (c *Consumer) processPartitions(ctx context.Context, fetches kgo.Fetches) []*kgo.Record {
	var waitGroup sync.WaitGroup
	committable := make(chan *kgo.Record, fetches.NumRecords())

	fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if record := c.processPartition(ctx, partition); record != nil {
				committable <- record
			}
		}()
	})

	waitGroup.Wait()
	close(committable)

	records := make([]*kgo.Record, 0)
	for record := range committable {
		records = append(records, record)
	}

	return records
}

func (c *Consumer) processPartition(ctx context.Context, partition kgo.FetchTopicPartition) *kgo.Record {
	var lastProcessed *kgo.Record

	for _, record := range partition.Records {
		if ctx.Err() != nil {
			break
		}

		if !c.processRecord(record) {
			break
		}

		lastProcessed = record
	}

	return lastProcessed
}

type ProcessResult string

const (
	ProcessResultOK        ProcessResult = "ok"
	ProcessResultDuplicate ProcessResult = "duplicate"
	ProcessResultDLQ       ProcessResult = "dlq"
)

func (c *Consumer) processRecord(record *kgo.Record) bool {
	ctx, span := c.client.ProcessSpan(record)
	defer span.End()

	command, err := DecodeCreateTripCommand(record.Value)

	reason := dlqReasonDecode
	var result HandleResult

	if err == nil {
		reason = dlqReasonProcessing
		result, err = c.handler.Handle(ctx, command)
	}

	if err == nil {
		var processResult ProcessResult
		switch result {
		case HandleResultDuplicate:
			processResult = ProcessResultDuplicate
		case HandleResultOK:
			processResult = ProcessResultOK
		}

		c.metrics.AddCommandsConsumed(ctx, processResult)
		return true
	}

	if dlqErr := c.dlq.Publish(ctx, record, reason, err); dlqErr != nil {
		c.logger.ErrorContext(
			ctx,
			"publish command to DLQ",
			"topic", record.Topic,
			"partition", record.Partition,
			"offset", record.Offset,
			"error", dlqErr,
		)
		return false
	}

	c.metrics.AddCommandsConsumed(ctx, ProcessResultDLQ)

	c.logger.ErrorContext(
		ctx,
		"trip command sent to DLQ",
		"topic", record.Topic,
		"partition", record.Partition,
		"offset", record.Offset,
		"error", err,
	)

	return true
}
