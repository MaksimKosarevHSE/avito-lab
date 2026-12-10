//go:generate go tool mockgen -source=${GOFILE} -destination=mocks_test.go -package=${GOPACKAGE}_test

package finish

import (
	"context"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
)

type TripRepository interface {
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (trip.Trip, error)
	Update(ctx context.Context, value trip.Trip) error
	AddStatusHistory(ctx context.Context, history trip.StatusHistory) error
}

type TxManager interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

type TripMetrics interface {
	TripCompleted(ctx context.Context)
}

type TripCompletedPublisher interface {
	PublishTripCompleted(ctx context.Context, value trip.Trip) error
}

type positionBroker interface {
	FinishTrip(tripID uuid.UUID)
}
