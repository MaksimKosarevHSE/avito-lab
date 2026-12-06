package position

import (
	"sync"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	watchpositions "github.com/MaksimKosarevHSE/avito-lab/internal/grpc/trip/watch_positions"
	"github.com/google/uuid"
)

type SimplePubSubBroker struct {
	mu            sync.Mutex
	bufferSize    int
	subscriptions map[uuid.UUID]map[*sub]struct{} // tripID -> Subs
	close         bool
}

type sub struct {
	positions chan position.Position
	tripID    uuid.UUID
	broker    *SimplePubSubBroker
	err       error
}

func (s *sub) Positions() <-chan position.Position {
	return s.positions
}

func (s *sub) Cancel() {
	s.broker.cancel(s)
}

func (s *sub) Err() error {
	return s.err
}

func NewSimplePubSubBroker(
	bufferSize int,
) *SimplePubSubBroker {
	return &SimplePubSubBroker{
		mu:            sync.Mutex{},
		bufferSize:    bufferSize,
		subscriptions: make(map[uuid.UUID]map[*sub]struct{}),
		close:         false,
	}
}

func (b *SimplePubSubBroker) Subscribe(tripID uuid.UUID) (watchpositions.Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.close {
		return nil, watchpositions.ErrBrokerClosed
	}

	newSub := &sub{
		positions: make(chan position.Position, b.bufferSize),
		broker:    b,
		tripID:    tripID,
	}
	if b.subscriptions[tripID] == nil {
		b.subscriptions[tripID] = make(map[*sub]struct{})
	}
	b.subscriptions[tripID][newSub] = struct{}{}
	return newSub, nil
}

func (b *SimplePubSubBroker) Publish(position position.Position) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.close {
		return watchpositions.ErrBrokerClosed
	}
	for sub := range b.subscriptions[position.TripID] {
		channel := sub.positions
		if len(channel) < b.bufferSize {
			channel <- position
		} else {
			sub.err = watchpositions.ErrBufferOverflow
			close(channel)
			b.free(sub)
		}
	}
	return nil
}

func (b *SimplePubSubBroker) FinishTrip(tripID uuid.UUID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for sub := range b.subscriptions[tripID] {
		sub.err = watchpositions.ErrTripFinished
		close(sub.positions)
		b.free(sub)
	}
	delete(b.subscriptions, tripID)
}

func (b *SimplePubSubBroker) cancel(sub *sub) {
	b.mu.Lock()
	defer b.mu.Unlock()
	close(sub.positions)
	b.free(sub)
}

func (b *SimplePubSubBroker) free(sub *sub) {
	delete(b.subscriptions[sub.tripID], sub)
	if len(b.subscriptions[sub.tripID]) == 0 {
		delete(b.subscriptions, sub.tripID)
	}
}

func (b *SimplePubSubBroker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.close {
		return
	}

	b.close = true
	for _, subscriptions := range b.subscriptions {
		for subscription := range subscriptions {
			close(subscription.positions)
			if subscription.err == nil {
				subscription.err = watchpositions.ErrBrokerClosed
			}
		}
	}
	clear(b.subscriptions)
}
