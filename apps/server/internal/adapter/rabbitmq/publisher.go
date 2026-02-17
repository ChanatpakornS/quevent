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

type Publisher struct {
	conn     *Connection
	channel  *amqp.Channel
	exchange string
}

func NewPublisher(conn *Connection, exchange string) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, errs.Wrap(errs.CodeQueuePublish, fmt.Errorf("open publisher channel: %w", err))
	}

	return &Publisher{
		conn:     conn,
		channel:  ch,
		exchange: exchange,
	}, nil
}

func (p *Publisher) Publish(ctx context.Context, msg *domain.QueueMessage) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return errs.Wrap(errs.CodeInvalidPayload, fmt.Errorf("marshal message: %w", err))
	}

	if p.channel == nil || p.channel.IsClosed() {
		ch, err := p.conn.Channel()
		if err != nil {
			return errs.Wrap(errs.CodeChannelClosed, fmt.Errorf("reopen publisher channel: %w", err))
		}
		p.channel = ch
	}

	err = p.channel.PublishWithContext(ctx,
		p.exchange,
		"",
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    msg.ID,
			Body:         body,
		},
	)
	if err != nil {
		return errs.Wrap(errs.CodeQueuePublish, fmt.Errorf("publish to exchange %s: %w", p.exchange, err))
	}

	logger.Debug("message published", "id", msg.ID, "exchange", p.exchange)
	return nil
}

func (p *Publisher) Close() error {
	if p.channel != nil && !p.channel.IsClosed() {
		logger.Info("publisher channel closing")
		return p.channel.Close()
	}
	return nil
}
