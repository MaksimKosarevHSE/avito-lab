package processedcommand

import (
	"context"

	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
)

type database interface {
	Execute(ctx context.Context, fn func(context.Context, postgres.Executor) error) error
}

var _ database = (*postgres.DB)(nil)
