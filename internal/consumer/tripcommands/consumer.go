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

		recordsToCommit, recordsToRetry := c.processPartitions(ctx, fetches)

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

		if len(recordsToRetry) != 0 {
			c.client.ResetOffsets(recordsToRetry...)
		}

		c.client.AllowRebalance()

		if ctx.Err() != nil {
			return
		}
	}
}

type partitionResult struct {
	recordToCommit *kgo.Record
	recordToRetry  *kgo.Record
}

func (c *Consumer) processPartitions(ctx context.Context, fetches kgo.Fetches) ([]*kgo.Record, []*kgo.Record) {
	var waitGroup sync.WaitGroup
	results := make(chan partitionResult, fetches.NumRecords())

	fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			result := c.processPartition(ctx, partition)
			if result.recordToCommit != nil || result.recordToRetry != nil {
				results <- result
			}
		}()
	})

	waitGroup.Wait()
	close(results)

	recordsToCommit := make([]*kgo.Record, 0)
	recordsToRetry := make([]*kgo.Record, 0)
	for result := range results {
		if result.recordToCommit != nil {
			recordsToCommit = append(recordsToCommit, result.recordToCommit)
		}
		if result.recordToRetry != nil {
			recordsToRetry = append(recordsToRetry, result.recordToRetry)
		}
	}

	return recordsToCommit, recordsToRetry
}

func (c *Consumer) processPartition(ctx context.Context, partition kgo.FetchTopicPartition) partitionResult {
	var result partitionResult

	for _, record := range partition.Records {
		if ctx.Err() != nil {
			break
		}

		if !c.processRecord(ctx, record) {
			result.recordToRetry = record
			return result
		}

		result.recordToCommit = record
	}

	return result
}

type ProcessResult string

const (
	ProcessResultOK        ProcessResult = "ok"
	ProcessResultDuplicate ProcessResult = "duplicate"
	ProcessResultDLQ       ProcessResult = "dlq"
)

func (c *Consumer) processRecord(parentCtx context.Context, record *kgo.Record) bool {
	ctx, span := c.client.ProcessSpan(record)
	defer span.End()
	ctx, cancel := context.WithCancel(ctx)
	stopCancel := context.AfterFunc(parentCtx, cancel)
	defer func() {
		stopCancel()
		cancel()
	}()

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
