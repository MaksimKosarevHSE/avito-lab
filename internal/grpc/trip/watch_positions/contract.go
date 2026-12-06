package watchpositions

import (
	"github.com/google/uuid"

	positionstream "github.com/MaksimKosarevHSE/avito-lab/internal/stream/position"
)

type PubSubBroker interface {
	Subscribe(tripID uuid.UUID) (positionstream.Subscription, error)
}
