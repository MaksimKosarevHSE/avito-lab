package position

import (
	"sync"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
)

type SimplePubSubBroker struct {
	mu            sync.Mutex
	bufferSize    int
	subscriptions map[uuid.UUID]map[*subscription]struct{}
	closed        bool
}

type subscription struct {
	positions chan position.Position
	tripID    uuid.UUID
	broker    *SimplePubSubBroker
	err       error
	closed    bool
}

func (s *subscription) Positions() <-chan position.Position {
	return s.positions
}

func (s *subscription) Cancel() {
	s.broker.cancel(s)
}

func (s *subscription) Err() error {
	s.broker.mu.Lock()
	defer s.broker.mu.Unlock()

	return s.err
}

func NewSimplePubSubBroker(bufferSize int) *SimplePubSubBroker {
	return &SimplePubSubBroker{
		bufferSize:    bufferSize,
		subscriptions: make(map[uuid.UUID]map[*subscription]struct{}),
	}
}

func (b *SimplePubSubBroker) Subscribe(tripID uuid.UUID) (Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return nil, ErrBrokerClosed
	}

	newSubscription := &subscription{
		positions: make(chan position.Position, b.bufferSize),
		tripID:    tripID,
		broker:    b,
	}
	subscriptions := b.subscriptions[tripID]
	if subscriptions == nil {
		subscriptions = make(map[*subscription]struct{})
		b.subscriptions[tripID] = subscriptions
	}
	subscriptions[newSubscription] = struct{}{}

	return newSubscription, nil
}

func (b *SimplePubSubBroker) Publish(value position.Position) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return ErrBrokerClosed
	}

	for subscription := range b.subscriptions[value.TripID] {
		select {
		case subscription.positions <- value:
		default:
			b.closeSubscriptionLocked(subscription, ErrBufferOverflow)
		}
	}

	return nil
}

func (b *SimplePubSubBroker) FinishTrip(tripID uuid.UUID) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for subscription := range b.subscriptions[tripID] {
		b.closeSubscriptionLocked(subscription, nil)
	}
}

func (b *SimplePubSubBroker) cancel(subscription *subscription) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.closeSubscriptionLocked(subscription, nil)
}

func (b *SimplePubSubBroker) closeSubscriptionLocked(subscription *subscription, err error) {
	if subscription.closed {
		return
	}

	subscription.closed = true
	subscription.err = err

	subscriptions := b.subscriptions[subscription.tripID]
	delete(subscriptions, subscription)
	if len(subscriptions) == 0 {
		delete(b.subscriptions, subscription.tripID)
	}

	close(subscription.positions)
}

func (b *SimplePubSubBroker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return
	}

	b.closed = true
	for _, subscriptions := range b.subscriptions {
		for subscription := range subscriptions {
			b.closeSubscriptionLocked(subscription, ErrBrokerClosed)
		}
	}
}
