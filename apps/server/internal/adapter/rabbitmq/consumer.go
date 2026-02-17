package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	"quevent/internal/common/errs"
	"quevent/internal/common/logger"
	"quevent/internal/core/domain"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn    *Connection
	channel *amqp.Channel
	queue   string
}

func NewConsumer(conn *Connection, queue string) (*Consumer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, errs.Wrap(errs.CodeQueueConsume, fmt.Errorf("open consumer channel: %w", err))
	}

	err = ch.Qos(1, 0, false)
	if err != nil {
		ch.Close()
		return nil, errs.Wrap(errs.CodeQueueConsume, fmt.Errorf("set consumer qos: %w", err))
	}

	return &Consumer{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

func (c *Consumer) Consume(ctx context.Context, handler func(msg *domain.QueueMessage) error) error {
	if c.channel == nil || c.channel.IsClosed() {
		ch, err := c.conn.Channel()
		if err != nil {
			return errs.Wrap(errs.CodeChannelClosed, fmt.Errorf("reopen consumer channel: %w", err))
		}
		if err := ch.Qos(1, 0, false); err != nil {
			ch.Close()
			return errs.Wrap(errs.CodeQueueConsume, fmt.Errorf("set consumer qos: %w", err))
		}
		c.channel = ch
	}

	deliveries, err := c.channel.Consume(
		c.queue,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return errs.Wrap(errs.CodeQueueConsume, fmt.Errorf("consume from queue %s: %w", c.queue, err))
	}

	logger.Info("consumer started", "queue", c.queue)

	go func() {
		for {
			select {
			case <-ctx.Done():
				logger.Info("consumer stopping", "queue", c.queue, "reason", ctx.Err())
				return
			case delivery, ok := <-deliveries:
				if !ok {
					logger.Warn("consumer delivery channel closed", "queue", c.queue)
					return
				}
				c.processDelivery(delivery, handler)
			}
		}
	}()

	return nil
}

func (c *Consumer) processDelivery(delivery amqp.Delivery, handler func(msg *domain.QueueMessage) error) {
	var msg domain.QueueMessage
	if err := json.Unmarshal(delivery.Body, &msg); err != nil {
		logger.Error("failed to unmarshal message", "error", err, "body", string(delivery.Body))
		delivery.Nack(false, false)
		return
	}

	logger.Debug("message received", "id", msg.ID, "status", msg.Status)

	if err := handler(&msg); err != nil {
		logger.Error("failed to handle message", "id", msg.ID, "error", err)
		delivery.Nack(false, true)
		return
	}

	delivery.Ack(false)
	logger.Debug("message acknowledged", "id", msg.ID)
}

func (c *Consumer) Close() error {
	if c.channel != nil && !c.channel.IsClosed() {
		logger.Info("consumer channel closing", "queue", c.queue)
		return c.channel.Close()
	}
	return nil
}
