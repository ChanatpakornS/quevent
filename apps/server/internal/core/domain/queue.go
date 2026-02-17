package domain

import "time"

type MessageStatus string

const (
	StatusPending    MessageStatus = "pending"
	StatusProcessing MessageStatus = "processing"
	StatusCompleted  MessageStatus = "completed"
	StatusFailed     MessageStatus = "failed"
)

type QueueMessage struct {
	ID        string        `json:"id"`
	Payload   string        `json:"payload"`
	Status    MessageStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type QueueEvent struct {
	Type        string        `json:"type"`
	Message     *QueueMessage `json:"message,omitempty"`
	Reservation *Reservation  `json:"reservation,omitempty"`
	Product     *Product      `json:"product,omitempty"`
	QueueStats  *QueueStats   `json:"queue_stats,omitempty"`
}

// Reservation event type constants
const (
	EventQueueJoined          = "queue.joined"
	EventQueuePositionUpdated = "queue.position_updated"
	EventReservationReady     = "reservation.ready"
	EventReservationExpired   = "reservation.expired"
	EventReservationCompleted = "reservation.completed"
	EventReservationCancelled = "reservation.cancelled"
	EventProductUpdated       = "product.updated"
	EventQueueStatsUpdated    = "queue.stats_updated"
)
