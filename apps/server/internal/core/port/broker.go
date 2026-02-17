package port

import "quevent/internal/core/domain"

type Broker interface {
	Subscribe() chan domain.QueueEvent
	Unsubscribe(ch chan domain.QueueEvent)
	Broadcast(event domain.QueueEvent)
	Start()
	Stop()
}
