package position

import (
	"errors"

	domainposition "github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
)

type Subscription interface {
	Positions() <-chan domainposition.Position
	Cancel()
	Err() error
}

var (
	ErrBrokerClosed   = errors.New("broker closed")
	ErrBufferOverflow = errors.New("subscriber is too slow")
)
