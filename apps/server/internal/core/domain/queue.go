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
	Type    string        `json:"type"`
	Message *QueueMessage `json:"message"`
}
