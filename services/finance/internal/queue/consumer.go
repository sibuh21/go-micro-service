package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"common/events"
	"common/messaging"
	"finance-service/internal/domain"
)

// FinanceConsumer handles financial events
type FinanceConsumer struct {
	consumer *messaging.Consumer
	svc      domain.FinanceService
	logger   *slog.Logger
}

func NewFinanceConsumer(svc domain.FinanceService, consumer *messaging.Consumer, logger *slog.Logger) *FinanceConsumer {
	return &FinanceConsumer{
		consumer: consumer,
		svc:      svc,
		logger:   logger,
	}
}

func (c *FinanceConsumer) Start(ctx context.Context) error {
	// Subscribe to Receivable events
	err := c.consumer.Subscribe(ctx, "finance.receivable.queue", events.TopicReceivableReceipt, events.ExchangeFinance, 
		func(ctx context.Context, body []byte) error {
			return c.processMessage(ctx, body, events.TopicReceivableReceipt)
		})
	if err != nil {
		return fmt.Errorf("failed to subscribe to receivable events: %w", err)
	}

	// Subscribe to Payable events
	err = c.consumer.Subscribe(ctx, "finance.payable.queue", events.TopicPayableReceipt, events.ExchangeFinance,
		func(ctx context.Context, body []byte) error {
			return c.processMessage(ctx, body, events.TopicPayableReceipt)
		})
	if err != nil {
		return fmt.Errorf("failed to subscribe to payable events: %w", err)
	}

	c.logger.Info("Finance Consumer started and waiting for messages...")
	<-ctx.Done()
	return nil
}

func (c *FinanceConsumer) processMessage(ctx context.Context, body []byte, topic string) error {
	var event events.ReceiptEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	event.EventType = topic

	if err := c.svc.ProcessReceiptEvent(ctx, &event); err != nil {
		return fmt.Errorf("failed to process event: %w", err)
	}

	c.logger.Info("Successfully processed financial event", "topic", topic, "receipt_id", event.ReceiptID)
	return nil
}
