package service

import (
	"context"
	"time"

	"quevent/internal/common/errs"
	"quevent/internal/common/logger"
	"quevent/internal/core/domain"
	"quevent/internal/core/port"

	"github.com/google/uuid"
)

type QueueService struct {
	publisher port.QueuePublisher
	consumer  port.QueueConsumer
	broker    port.Broker
}

func NewQueueService(publisher port.QueuePublisher, consumer port.QueueConsumer, broker port.Broker) *QueueService {
	return &QueueService{
		publisher: publisher,
		consumer:  consumer,
		broker:    broker,
	}
}

func (s *QueueService) Publish(ctx context.Context, payload string) (*domain.QueueMessage, error) {
	if payload == "" {
		return nil, errs.New(errs.CodeInvalidPayload)
	}

	now := time.Now().UTC()
	msg := &domain.QueueMessage{
		ID:        uuid.NewString(),
		Payload:   payload,
		Status:    domain.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.publisher.Publish(ctx, msg); err != nil {
		return nil, err
	}

	s.broker.Broadcast(domain.QueueEvent{
		Type:    "message.published",
		Message: msg,
	})

	logger.Info("message published", "id", msg.ID)
	return msg, nil
}

func (s *QueueService) StartConsumer(ctx context.Context) error {
	return s.consumer.Consume(ctx, func(msg *domain.QueueMessage) error {
		msg.Status = domain.StatusProcessing
		msg.UpdatedAt = time.Now().UTC()

		s.broker.Broadcast(domain.QueueEvent{
			Type:    "message.processing",
			Message: msg,
		})

		logger.Info("message processing", "id", msg.ID)

		time.Sleep(500 * time.Millisecond)

		msg.Status = domain.StatusCompleted
		msg.UpdatedAt = time.Now().UTC()

		s.broker.Broadcast(domain.QueueEvent{
			Type:    "message.completed",
			Message: msg,
		})

		logger.Info("message completed", "id", msg.ID)
		return nil
	})
}

func (s *QueueService) Subscribe(done <-chan struct{}, events chan<- domain.QueueEvent) error {
	ch := s.broker.Subscribe()

	go func() {
		defer s.broker.Unsubscribe(ch)
		for {
			select {
			case <-done:
				return
			case event, ok := <-ch:
				if !ok {
					return
				}
				select {
				case events <- event:
				case <-done:
					return
				}
			}
		}
	}()

	return nil
}
