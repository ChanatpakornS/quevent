package service

import (
	"context"
	"sort"
	"sync"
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

	mu           sync.RWMutex
	reservations map[string]*domain.Reservation
	sessionIndex map[string]string   // sessionID:productID -> reservationID
	queues       map[string][]string // productID -> ordered list of reservation IDs
	products     map[string]*domain.Product

	stopExpiry chan struct{}
}

func NewQueueService(publisher port.QueuePublisher, consumer port.QueueConsumer, broker port.Broker) *QueueService {
	svc := &QueueService{
		publisher:    publisher,
		consumer:     consumer,
		broker:       broker,
		reservations: make(map[string]*domain.Reservation),
		sessionIndex: make(map[string]string),
		queues:       make(map[string][]string),
		products:     make(map[string]*domain.Product),
		stopExpiry:   make(chan struct{}),
	}

	svc.seedDefaultProduct()
	go svc.expirationLoop()

	return svc
}

func (s *QueueService) seedDefaultProduct() {
	s.products["default"] = &domain.Product{
		ID:                  "default",
		Name:                "Limited Edition Sneakers",
		TotalStock:          50,
		RemainingStock:      50,
		MaxConcurrentBuyers: 3,
		PurchaseWindowSecs:  120,
	}
}

// ---------------------------------------------------------------------------
// Original message queue methods (kept for backward compatibility)
// ---------------------------------------------------------------------------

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

// ---------------------------------------------------------------------------
// Reservation queue methods
// ---------------------------------------------------------------------------

func (s *QueueService) JoinQueue(ctx context.Context, req domain.JoinQueueRequest) (*domain.Reservation, error) {
	if req.SessionID == "" {
		return nil, errs.New(errs.CodeSessionRequired)
	}

	if req.ProductID == "" {
		req.ProductID = "default"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	product, ok := s.products[req.ProductID]
	if !ok {
		return nil, errs.New(errs.CodeProductNotFound)
	}

	if !product.HasStock() {
		return nil, errs.New(errs.CodeProductOutOfStock)
	}

	sessionKey := req.SessionID + ":" + req.ProductID
	if existingID, exists := s.sessionIndex[sessionKey]; exists {
		if existing, ok := s.reservations[existingID]; ok && existing.IsActive() {
			return nil, errs.New(errs.CodeAlreadyInQueue)
		}
	}

	position := s.nextPositionLocked(req.ProductID)
	now := time.Now().UTC()

	reservation := &domain.Reservation{
		ID:        uuid.NewString(),
		SessionID: req.SessionID,
		ProductID: req.ProductID,
		Position:  position,
		Status:    domain.ReservationStatusWaiting,
		JoinedAt:  now,
		UpdatedAt: now,
	}

	s.reservations[reservation.ID] = reservation
	s.sessionIndex[sessionKey] = reservation.ID
	s.queues[req.ProductID] = append(s.queues[req.ProductID], reservation.ID)

	logger.Info("user joined queue",
		"reservation_id", reservation.ID,
		"session_id", req.SessionID,
		"product_id", req.ProductID,
		"position", position,
	)

	productCopy := *product
	s.broadcastEvent(domain.EventQueueJoined, reservation, &productCopy)

	s.promoteWaitingLocked(req.ProductID)

	stats := s.computeStatsLocked(req.ProductID)
	s.broker.Broadcast(domain.QueueEvent{
		Type:       domain.EventQueueStatsUpdated,
		QueueStats: stats,
		Product:    &productCopy,
	})

	return reservation, nil
}

func (s *QueueService) GetPosition(ctx context.Context, reservationID string) (*domain.PositionInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	reservation, ok := s.reservations[reservationID]
	if !ok {
		return nil, errs.New(errs.CodeReservationNotFound)
	}

	product, ok := s.products[reservation.ProductID]
	if !ok {
		return nil, errs.New(errs.CodeProductNotFound)
	}

	aheadCount := s.countAheadLocked(reservation)
	productCopy := *product

	return &domain.PositionInfo{
		ReservationID: reservation.ID,
		Position:      reservation.Position,
		Status:        reservation.Status,
		AheadCount:    aheadCount,
		ExpiresAt:     reservation.ExpiresAt,
		Product:       &productCopy,
	}, nil
}

func (s *QueueService) CompletePurchase(ctx context.Context, req domain.CompleteRequest) (*domain.Reservation, error) {
	if req.SessionID == "" {
		return nil, errs.New(errs.CodeSessionRequired)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	reservation, ok := s.reservations[req.ReservationID]
	if !ok {
		return nil, errs.New(errs.CodeReservationNotFound)
	}

	if reservation.SessionID != req.SessionID {
		return nil, errs.New(errs.CodeSessionMismatch)
	}

	if reservation.Status == domain.ReservationStatusExpired {
		return nil, errs.New(errs.CodeReservationExpired)
	}

	if reservation.Status == domain.ReservationStatusCancelled {
		return nil, errs.New(errs.CodeReservationCancelled)
	}

	if reservation.Status != domain.ReservationStatusReady && reservation.Status != domain.ReservationStatusPurchasing {
		return nil, errs.New(errs.CodeReservationNotReady)
	}

	if reservation.ExpiresAt != nil && time.Now().UTC().After(*reservation.ExpiresAt) {
		s.expireReservationLocked(reservation)
		return nil, errs.New(errs.CodeReservationExpired)
	}

	product, ok := s.products[reservation.ProductID]
	if !ok {
		return nil, errs.New(errs.CodeProductNotFound)
	}

	if !product.HasStock() {
		s.expireReservationLocked(reservation)
		return nil, errs.New(errs.CodeProductOutOfStock)
	}

	now := time.Now().UTC()
	reservation.Status = domain.ReservationStatusCompleted
	reservation.UpdatedAt = now

	product.RemainingStock--

	logger.Info("purchase completed",
		"reservation_id", reservation.ID,
		"session_id", reservation.SessionID,
		"product_id", reservation.ProductID,
		"remaining_stock", product.RemainingStock,
	)

	productCopy := *product
	s.broadcastEvent(domain.EventReservationCompleted, reservation, &productCopy)

	s.removeFromQueueLocked(reservation)

	s.promoteWaitingLocked(reservation.ProductID)

	stats := s.computeStatsLocked(reservation.ProductID)
	s.broker.Broadcast(domain.QueueEvent{
		Type:       domain.EventQueueStatsUpdated,
		QueueStats: stats,
		Product:    &productCopy,
	})

	s.broadcastPositionUpdatesLocked(reservation.ProductID)

	return reservation, nil
}

func (s *QueueService) CancelReservation(ctx context.Context, reservationID string, sessionID string) (*domain.Reservation, error) {
	if sessionID == "" {
		return nil, errs.New(errs.CodeSessionRequired)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	reservation, ok := s.reservations[reservationID]
	if !ok {
		return nil, errs.New(errs.CodeReservationNotFound)
	}

	if reservation.SessionID != sessionID {
		return nil, errs.New(errs.CodeSessionMismatch)
	}

	if reservation.IsTerminal() {
		return reservation, nil
	}

	now := time.Now().UTC()
	reservation.Status = domain.ReservationStatusCancelled
	reservation.UpdatedAt = now

	product := s.products[reservation.ProductID]
	productCopy := *product

	logger.Info("reservation cancelled",
		"reservation_id", reservation.ID,
		"session_id", reservation.SessionID,
	)

	s.broadcastEvent(domain.EventReservationCancelled, reservation, &productCopy)
	s.removeFromQueueLocked(reservation)

	s.promoteWaitingLocked(reservation.ProductID)

	stats := s.computeStatsLocked(reservation.ProductID)
	s.broker.Broadcast(domain.QueueEvent{
		Type:       domain.EventQueueStatsUpdated,
		QueueStats: stats,
		Product:    &productCopy,
	})

	s.broadcastPositionUpdatesLocked(reservation.ProductID)

	return reservation, nil
}

func (s *QueueService) GetQueueStats(ctx context.Context, productID string) (*domain.QueueStats, error) {
	if productID == "" {
		productID = "default"
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.products[productID]; !ok {
		return nil, errs.New(errs.CodeProductNotFound)
	}

	return s.computeStatsLocked(productID), nil
}

func (s *QueueService) GetProduct(ctx context.Context, productID string) (*domain.Product, error) {
	if productID == "" {
		productID = "default"
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	product, ok := s.products[productID]
	if !ok {
		return nil, errs.New(errs.CodeProductNotFound)
	}

	productCopy := *product
	return &productCopy, nil
}

func (s *QueueService) GetReservationBySession(ctx context.Context, sessionID string, productID string) (*domain.Reservation, error) {
	if sessionID == "" {
		return nil, errs.New(errs.CodeSessionRequired)
	}

	if productID == "" {
		productID = "default"
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	sessionKey := sessionID + ":" + productID
	reservationID, exists := s.sessionIndex[sessionKey]
	if !exists {
		return nil, errs.New(errs.CodeReservationNotFound)
	}

	reservation, ok := s.reservations[reservationID]
	if !ok {
		return nil, errs.New(errs.CodeReservationNotFound)
	}

	return reservation, nil
}

// ---------------------------------------------------------------------------
// Internal helpers (must be called with s.mu held)
// ---------------------------------------------------------------------------

func (s *QueueService) nextPositionLocked(productID string) int {
	maxPos := 0
	for _, id := range s.queues[productID] {
		if r, ok := s.reservations[id]; ok {
			if r.Position > maxPos {
				maxPos = r.Position
			}
		}
	}

	for _, r := range s.reservations {
		if r.ProductID == productID && r.Position > maxPos {
			maxPos = r.Position
		}
	}

	return maxPos + 1
}

func (s *QueueService) countAheadLocked(reservation *domain.Reservation) int {
	count := 0
	for _, id := range s.queues[reservation.ProductID] {
		r, ok := s.reservations[id]
		if !ok {
			continue
		}
		if r.ID == reservation.ID {
			break
		}
		if r.IsActive() && r.Status == domain.ReservationStatusWaiting {
			count++
		}
	}
	return count
}

func (s *QueueService) countActiveBuyersLocked(productID string) int {
	count := 0
	for _, r := range s.reservations {
		if r.ProductID == productID &&
			(r.Status == domain.ReservationStatusReady || r.Status == domain.ReservationStatusPurchasing) {
			count++
		}
	}
	return count
}

func (s *QueueService) promoteWaitingLocked(productID string) {
	product, ok := s.products[productID]
	if !ok {
		return
	}

	if !product.HasStock() {
		return
	}

	activeBuyers := s.countActiveBuyersLocked(productID)
	slotsAvailable := product.MaxConcurrentBuyers - activeBuyers

	if slotsAvailable <= 0 {
		return
	}

	promoted := 0
	for _, id := range s.queues[productID] {
		if promoted >= slotsAvailable {
			break
		}

		r, ok := s.reservations[id]
		if !ok {
			continue
		}

		if r.Status != domain.ReservationStatusWaiting {
			continue
		}

		now := time.Now().UTC()
		expiresAt := now.Add(time.Duration(product.PurchaseWindowSecs) * time.Second)

		r.Status = domain.ReservationStatusReady
		r.ReadyAt = &now
		r.ExpiresAt = &expiresAt
		r.UpdatedAt = now

		promoted++

		logger.Info("reservation promoted to ready",
			"reservation_id", r.ID,
			"session_id", r.SessionID,
			"expires_at", expiresAt,
		)

		productCopy := *product
		s.broadcastEvent(domain.EventReservationReady, r, &productCopy)
	}
}

func (s *QueueService) expireReservationLocked(r *domain.Reservation) {
	now := time.Now().UTC()
	r.Status = domain.ReservationStatusExpired
	r.UpdatedAt = now

	product := s.products[r.ProductID]
	var productCopy *domain.Product
	if product != nil {
		p := *product
		productCopy = &p
	}

	logger.Info("reservation expired",
		"reservation_id", r.ID,
		"session_id", r.SessionID,
	)

	s.broadcastEvent(domain.EventReservationExpired, r, productCopy)
	s.removeFromQueueLocked(r)
}

func (s *QueueService) removeFromQueueLocked(reservation *domain.Reservation) {
	queue := s.queues[reservation.ProductID]
	for i, id := range queue {
		if id == reservation.ID {
			s.queues[reservation.ProductID] = append(queue[:i], queue[i+1:]...)
			break
		}
	}

	sessionKey := reservation.SessionID + ":" + reservation.ProductID
	if existingID, ok := s.sessionIndex[sessionKey]; ok && existingID == reservation.ID {
		delete(s.sessionIndex, sessionKey)
	}
}

func (s *QueueService) computeStatsLocked(productID string) *domain.QueueStats {
	stats := &domain.QueueStats{}

	for _, r := range s.reservations {
		if r.ProductID != productID {
			continue
		}
		switch r.Status {
		case domain.ReservationStatusWaiting:
			stats.TotalWaiting++
		case domain.ReservationStatusReady, domain.ReservationStatusPurchasing:
			stats.TotalReady++
		case domain.ReservationStatusCompleted:
			stats.TotalCompleted++
		case domain.ReservationStatusExpired:
			stats.TotalExpired++
		}
	}

	if product, ok := s.products[productID]; ok {
		stats.RemainingStock = product.RemainingStock
	}

	return stats
}

func (s *QueueService) broadcastEvent(eventType string, reservation *domain.Reservation, product *domain.Product) {
	rCopy := *reservation

	event := domain.QueueEvent{
		Type:        eventType,
		Reservation: &rCopy,
		Product:     product,
	}
	s.broker.Broadcast(event)
}

func (s *QueueService) broadcastPositionUpdatesLocked(productID string) {
	queue := s.queues[productID]
	waitingPos := 0
	for _, id := range queue {
		r, ok := s.reservations[id]
		if !ok {
			continue
		}
		if r.Status == domain.ReservationStatusWaiting {
			waitingPos++
			rCopy := *r
			rCopy.Position = waitingPos

			r.Position = waitingPos

			product := s.products[productID]
			var productCopy *domain.Product
			if product != nil {
				p := *product
				productCopy = &p
			}

			s.broker.Broadcast(domain.QueueEvent{
				Type:        domain.EventQueuePositionUpdated,
				Reservation: &rCopy,
				Product:     productCopy,
			})
		}
	}
}

// ---------------------------------------------------------------------------
// Expiration loop
// ---------------------------------------------------------------------------

func (s *QueueService) expirationLoop() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopExpiry:
			return
		case <-ticker.C:
			s.checkExpirations()
		}
	}
}

func (s *QueueService) checkExpirations() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()

	productsToPromote := make(map[string]bool)

	var expired []*domain.Reservation
	for _, r := range s.reservations {
		if (r.Status == domain.ReservationStatusReady || r.Status == domain.ReservationStatusPurchasing) &&
			r.ExpiresAt != nil && now.After(*r.ExpiresAt) {
			expired = append(expired, r)
		}
	}

	sort.Slice(expired, func(i, j int) bool {
		return expired[i].Position < expired[j].Position
	})

	for _, r := range expired {
		s.expireReservationLocked(r)
		productsToPromote[r.ProductID] = true
	}

	for productID := range productsToPromote {
		s.promoteWaitingLocked(productID)

		product := s.products[productID]
		var productCopy *domain.Product
		if product != nil {
			p := *product
			productCopy = &p
		}

		stats := s.computeStatsLocked(productID)
		s.broker.Broadcast(domain.QueueEvent{
			Type:       domain.EventQueueStatsUpdated,
			QueueStats: stats,
			Product:    productCopy,
		})

		s.broadcastPositionUpdatesLocked(productID)
	}
}

func (s *QueueService) Stop() {
	close(s.stopExpiry)
}
