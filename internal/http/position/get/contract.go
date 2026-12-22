package get

import (
	"context"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
)

type positionGetter interface {
	GetList(ctx context.Context, tripID uuid.UUID, filter position.ListFilter) ([]position.Position, error)
}
