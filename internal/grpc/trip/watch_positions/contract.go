package watchpositions

import (
	"errors"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	"github.com/google/uuid"
)

type Subscription interface {
	Positions() <-chan position.Position
	Cancel()
	Err() error
}

type PubSubBroker interface {
	Subscribe(tripID uuid.UUID) (Subscription, error)
}

var (
	ErrBrokerClosed   = errors.New("Broker closed")
	ErrTripFinished   = errors.New("Trip finished")
	ErrBufferOverflow = errors.New("Subscriber is too slow")
)
