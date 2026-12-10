package watchpositions

import (
	"context"

	"github.com/google/uuid"

	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	positionstream "github.com/MaksimKosarevHSE/avito-lab/internal/stream/position"
)

type PubSubBroker interface {
	Subscribe(tripID uuid.UUID) (positionstream.Subscription, error)
}

type tripGetter interface {
	Get(ctx context.Context, id uuid.UUID) (domaintrip.Trip, error)
}
