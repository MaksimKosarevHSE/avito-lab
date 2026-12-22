//go:generate go tool mockgen -source=${GOFILE} -destination=mocks_test.go -package=${GOPACKAGE}_test

package addposition

import (
	"context"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	createuc "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/position/create"
)

type positionCreator interface {
	Create(ctx context.Context, input createuc.Input) (position.Position, error)
}
