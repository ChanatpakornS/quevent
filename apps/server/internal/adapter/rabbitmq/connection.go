package rabbitmq

import (
	"fmt"
	"sync"
	"time"

	"quevent/internal/common/errs"
	"quevent/internal/common/logger"
	"quevent/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Connection struct {
	cfg         config.RabbitMQConfig
	conn        *amqp.Connection
	mu          sync.RWMutex
	closeCh     chan struct{}
	notifyClose chan *amqp.Error
}

func NewConnection(cfg config.RabbitMQConfig) *Connection {
	return &Connection{
		cfg:     cfg,
		closeCh: make(chan struct{}),
	}
}

func (c *Connection) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := amqp.Dial(c.cfg.URL)
	if err != nil {
		return errs.Wrap(errs.CodeQueueConnect, fmt.Errorf("dial rabbitmq: %w", err))
	}

	c.conn = conn
	c.notifyClose = conn.NotifyClose(make(chan *amqp.Error, 1))

	go c.handleReconnect()

	logger.Info("rabbitmq connected", "url", c.cfg.URL)
	return nil
}

func (c *Connection) Channel() (*amqp.Channel, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.conn == nil || c.conn.IsClosed() {
		return nil, errs.New(errs.CodeConnectionClosed)
	}

	ch, err := c.conn.Channel()
	if err != nil {
		return nil, errs.Wrap(errs.CodeChannelClosed, err)
	}

	return ch, nil
}

func (c *Connection) DeclareTopology(ch *amqp.Channel) error {
	err := ch.ExchangeDeclare(
		c.cfg.Exchange,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return errs.Wrap(errs.CodeQueueConnect, fmt.Errorf("declare exchange: %w", err))
	}

	_, err = ch.QueueDeclare(
		c.cfg.QueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return errs.Wrap(errs.CodeQueueConnect, fmt.Errorf("declare queue: %w", err))
	}

	err = ch.QueueBind(
		c.cfg.QueueName,
		"",
		c.cfg.Exchange,
		false,
		nil,
	)
	if err != nil {
		return errs.Wrap(errs.CodeQueueConnect, fmt.Errorf("bind queue: %w", err))
	}

	logger.Info("rabbitmq topology declared",
		"exchange", c.cfg.Exchange,
		"queue", c.cfg.QueueName,
	)
	return nil
}

func (c *Connection) handleReconnect() {
	for {
		select {
		case <-c.closeCh:
			return
		case amqpErr, ok := <-c.notifyClose:
			if !ok {
				return
			}
			logger.Error("rabbitmq connection lost", "error", amqpErr)
			c.reconnect()
		}
	}
}

func (c *Connection) reconnect() {
	for attempt := 1; ; attempt++ {
		select {
		case <-c.closeCh:
			return
		default:
		}

		delay := time.Duration(attempt) * 2 * time.Second
		if delay > 30*time.Second {
			delay = 30 * time.Second
		}

		logger.Info("rabbitmq reconnecting", "attempt", attempt, "delay", delay)
		time.Sleep(delay)

		if err := c.Connect(); err != nil {
			logger.Error("rabbitmq reconnect failed", "attempt", attempt, "error", err)
			continue
		}

		ch, err := c.Channel()
		if err != nil {
			logger.Error("rabbitmq channel after reconnect failed", "error", err)
			continue
		}
		defer ch.Close()

		if err := c.DeclareTopology(ch); err != nil {
			logger.Error("rabbitmq topology after reconnect failed", "error", err)
			continue
		}

		logger.Info("rabbitmq reconnected", "attempt", attempt)
		return
	}
}

func (c *Connection) Close() error {
	close(c.closeCh)

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil && !c.conn.IsClosed() {
		logger.Info("rabbitmq connection closing")
		return c.conn.Close()
	}
	return nil
}
