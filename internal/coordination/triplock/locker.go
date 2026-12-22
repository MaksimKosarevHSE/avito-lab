package triplock

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type Locker struct {
	mu      sync.Mutex
	entries map[uuid.UUID]*entry
}

type entry struct {
	held  chan struct{}
	users int
}

func (l *Locker) Lock(ctx context.Context, tripID uuid.UUID) (func(), error) {
	l.mu.Lock()
	if l.entries == nil {
		l.entries = make(map[uuid.UUID]*entry)
	}
	current := l.entries[tripID]
	if current == nil {
		current = &entry{held: make(chan struct{}, 1)}
		l.entries[tripID] = current
	}
	current.users++
	l.mu.Unlock()

	unlock := func() {
		<-current.held
		l.release(tripID, current)
	}

	select {
	case current.held <- struct{}{}:
		if err := ctx.Err(); err != nil {
			unlock()
			return nil, err
		}
		return unlock, nil
	case <-ctx.Done():
		l.release(tripID, current)
		return nil, ctx.Err()
	}
}

func (l *Locker) release(tripID uuid.UUID, current *entry) {
	l.mu.Lock()
	defer l.mu.Unlock()

	current.users--
	if current.users == 0 {
		delete(l.entries, tripID)
	}
}
