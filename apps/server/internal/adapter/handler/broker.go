package handler

import (
	"sync"

	"quevent/internal/common/logger"
	"quevent/internal/core/domain"
)

type Broker struct {
	subscribers map[chan domain.QueueEvent]struct{}
	mu          sync.RWMutex
	broadcast   chan domain.QueueEvent
	done        chan struct{}
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[chan domain.QueueEvent]struct{}),
		broadcast:   make(chan domain.QueueEvent, 256),
		done:        make(chan struct{}),
	}
}

func (b *Broker) Subscribe() chan domain.QueueEvent {
	ch := make(chan domain.QueueEvent, 64)

	b.mu.Lock()
	b.subscribers[ch] = struct{}{}
	b.mu.Unlock()

	logger.Debug("sse client subscribed", "total", b.Len())
	return ch
}

func (b *Broker) Unsubscribe(ch chan domain.QueueEvent) {
	b.mu.Lock()
	delete(b.subscribers, ch)
	close(ch)
	b.mu.Unlock()

	logger.Debug("sse client unsubscribed", "total", b.Len())
}

func (b *Broker) Broadcast(event domain.QueueEvent) {
	select {
	case b.broadcast <- event:
	default:
		logger.Warn("broker broadcast channel full, dropping event", "type", event.Type)
	}
}

func (b *Broker) Start() {
	logger.Info("sse broker started")
	go func() {
		for {
			select {
			case <-b.done:
				return
			case event := <-b.broadcast:
				b.mu.RLock()
				for ch := range b.subscribers {
					select {
					case ch <- event:
					default:
						logger.Warn("sse subscriber channel full, dropping event", "type", event.Type)
					}
				}
				b.mu.RUnlock()
			}
		}
	}()
}

func (b *Broker) Stop() {
	close(b.done)

	b.mu.Lock()
	for ch := range b.subscribers {
		close(ch)
		delete(b.subscribers, ch)
	}
	b.mu.Unlock()

	logger.Info("sse broker stopped")
}

func (b *Broker) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subscribers)
}
