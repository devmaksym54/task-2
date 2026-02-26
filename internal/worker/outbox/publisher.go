package outbox

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/IBM/sarama"
	"github.com/dawitel/task-2/internal/pkg/logger"
	"google.golang.org/api/iterator"
)

const pendingStatus = "pending"
const processedStatus = "processed"
const defaultBatchSize = 100

type OutboxRow struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	CreatedAt   time.Time
}

type Publisher struct {
	client     *spanner.Client
	producer   sarama.SyncProducer
	topic      string
	batchSize  int
	pollSleep  time.Duration
}

func NewPublisher(client *spanner.Client, producer sarama.SyncProducer, topic string, batchSize int, pollSleep time.Duration) *Publisher {
	if batchSize <= 0 {
		batchSize = defaultBatchSize
	}
	if pollSleep <= 0 {
		pollSleep = 5 * time.Second
	}
	return &Publisher{
		client:    client,
		producer:  producer,
		topic:     topic,
		batchSize: batchSize,
		pollSleep: pollSleep,
	}
}

func (p *Publisher) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := p.processBatch(ctx); err != nil {
			logger.Error("outbox process batch failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(p.pollSleep):
		}
	}
}

func (p *Publisher) processBatch(ctx context.Context) error {
	rows, err := p.fetchPending(ctx)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	for _, row := range rows {
		if err := p.publishAndMark(ctx, row); err != nil {
			return err
		}
	}
	return nil
}

func (p *Publisher) fetchPending(ctx context.Context) ([]OutboxRow, error) {
	stmt := spanner.Statement{
		SQL: `SELECT event_id, event_type, aggregate_id, payload, created_at 
		      FROM outbox_events 
		      WHERE status = @status 
		      ORDER BY created_at 
		      LIMIT @limit`,
		Params: map[string]interface{}{
			"status": pendingStatus,
			"limit":  int64(p.batchSize),
		},
	}
	iter := p.client.Single().Query(ctx, stmt)
	defer iter.Stop()
	var rows []OutboxRow
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var r OutboxRow
		if err := row.Columns(&r.EventID, &r.EventType, &r.AggregateID, &r.Payload, &r.CreatedAt); err != nil {
			return nil, err
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func (p *Publisher) publishAndMark(ctx context.Context, row OutboxRow) error {
	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(row.AggregateID),
		Value: sarama.ByteEncoder(row.Payload),
	}
	_, _, err := p.producer.SendMessage(msg)
	if err != nil {
		return err
	}
	_, err = p.client.ReadWriteTransaction(ctx, func(ctx context.Context, tx *spanner.ReadWriteTransaction) error {
		stmt := spanner.Statement{
			SQL: `UPDATE outbox_events SET status = @status, processed_at = @processed_at WHERE event_id = @event_id`,
			Params: map[string]interface{}{
				"status":       processedStatus,
				"processed_at": time.Now(),
				"event_id":     row.EventID,
			},
		}
		_, err := tx.Update(ctx, stmt)
		return err
	})
	return err
}
