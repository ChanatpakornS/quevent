package port

import (
	"context"

	"quevent/internal/core/domain"
)

type QueueService interface {
	Publish(ctx context.Context, payload string) (*domain.QueueMessage, error)
	Subscribe(done <-chan struct{}, events chan<- domain.QueueEvent) error
}

type QueuePublisher interface {
	Publish(ctx context.Context, msg *domain.QueueMessage) error
	Close() error
}

type QueueConsumer interface {
	Consume(ctx context.Context, handler func(msg *domain.QueueMessage) error) error
	Close() error
}
