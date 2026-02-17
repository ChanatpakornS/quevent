package domain

import "time"

type ReservationStatus string

const (
	ReservationStatusWaiting    ReservationStatus = "waiting"
	ReservationStatusReady      ReservationStatus = "ready"
	ReservationStatusPurchasing ReservationStatus = "purchasing"
	ReservationStatusCompleted  ReservationStatus = "completed"
	ReservationStatusExpired    ReservationStatus = "expired"
	ReservationStatusCancelled  ReservationStatus = "cancelled"
)

type Reservation struct {
	ID        string            `json:"id"`
	SessionID string            `json:"session_id"`
	ProductID string            `json:"product_id"`
	Position  int               `json:"position"`
	Status    ReservationStatus `json:"status"`
	JoinedAt  time.Time         `json:"joined_at"`
	ReadyAt   *time.Time        `json:"ready_at,omitempty"`
	ExpiresAt *time.Time        `json:"expires_at,omitempty"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (r *Reservation) IsTerminal() bool {
	return r.Status == ReservationStatusCompleted ||
		r.Status == ReservationStatusExpired ||
		r.Status == ReservationStatusCancelled
}

func (r *Reservation) IsActive() bool {
	return r.Status == ReservationStatusWaiting ||
		r.Status == ReservationStatusReady ||
		r.Status == ReservationStatusPurchasing
}

type Product struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	TotalStock          int    `json:"total_stock"`
	RemainingStock      int    `json:"remaining_stock"`
	MaxConcurrentBuyers int    `json:"max_concurrent_buyers"`
	PurchaseWindowSecs  int    `json:"purchase_window_secs"`
}

func (p *Product) HasStock() bool {
	return p.RemainingStock > 0
}

type ReservationEvent struct {
	Type        string       `json:"type"`
	Reservation *Reservation `json:"reservation,omitempty"`
	Product     *Product     `json:"product,omitempty"`
	QueueStats  *QueueStats  `json:"queue_stats,omitempty"`
}

type QueueStats struct {
	TotalWaiting   int `json:"total_waiting"`
	TotalReady     int `json:"total_ready"`
	TotalCompleted int `json:"total_completed"`
	TotalExpired   int `json:"total_expired"`
	RemainingStock int `json:"remaining_stock"`
}

type JoinQueueRequest struct {
	SessionID string `json:"session_id"`
	ProductID string `json:"product_id"`
}

type CompleteRequest struct {
	ReservationID string `json:"reservation_id"`
	SessionID     string `json:"session_id"`
}

type PositionInfo struct {
	ReservationID string            `json:"reservation_id"`
	Position      int               `json:"position"`
	Status        ReservationStatus `json:"status"`
	AheadCount    int               `json:"ahead_count"`
	ExpiresAt     *time.Time        `json:"expires_at,omitempty"`
	Product       *Product          `json:"product"`
}
