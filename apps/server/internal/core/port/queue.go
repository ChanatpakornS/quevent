package port

import (
	"context"

	"quevent/internal/core/domain"
)

type QueueService interface {
	// Original message queue methods
	Publish(ctx context.Context, payload string) (*domain.QueueMessage, error)
	Subscribe(done <-chan struct{}, events chan<- domain.QueueEvent) error

	// Reservation queue methods
	JoinQueue(ctx context.Context, req domain.JoinQueueRequest) (*domain.Reservation, error)
	GetPosition(ctx context.Context, reservationID string) (*domain.PositionInfo, error)
	CompletePurchase(ctx context.Context, req domain.CompleteRequest) (*domain.Reservation, error)
	CancelReservation(ctx context.Context, reservationID string, sessionID string) (*domain.Reservation, error)
	GetQueueStats(ctx context.Context, productID string) (*domain.QueueStats, error)
	GetProduct(ctx context.Context, productID string) (*domain.Product, error)
	GetReservationBySession(ctx context.Context, sessionID string, productID string) (*domain.Reservation, error)
}

type QueuePublisher interface {
	Publish(ctx context.Context, msg *domain.QueueMessage) error
	Close() error
}

type QueueConsumer interface {
	Consume(ctx context.Context, handler func(msg *domain.QueueMessage) error) error
	Close() error
}
