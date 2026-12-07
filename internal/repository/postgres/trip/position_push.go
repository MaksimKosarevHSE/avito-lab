package trip

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
)

const positionPushRequiredQuery = `
SELECT EXISTS (
    SELECT 1
    FROM trips
    WHERE id = $1
      AND status = 'active'
      AND COALESCE(last_position_at, started_at) = $2
)
`

func (r *Repository) IsPositionPushRequired(ctx context.Context, tripID uuid.UUID, lastTrackedAt time.Time) (bool, error) {
	var required bool
	err := r.db.Execute(ctx, func(queryCtx context.Context, executor postgres.Executor) error {
		return executor.QueryRow(queryCtx, positionPushRequiredQuery, tripID, lastTrackedAt).Scan(&required)
	})
	if err != nil {
		return false, fmt.Errorf("check whether position push is required: %w", err)
	}

	return required, nil
}
