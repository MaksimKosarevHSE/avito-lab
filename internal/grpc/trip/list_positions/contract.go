//go:generate go tool mockgen -source=${GOFILE} -destination=mocks_test.go -package=${GOPACKAGE}_test

package listpositions

import (
	"context"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
)

type positionGetter interface {
	GetList(ctx context.Context, tripID uuid.UUID, filter position.ListFilter) ([]position.Position, error)
}
