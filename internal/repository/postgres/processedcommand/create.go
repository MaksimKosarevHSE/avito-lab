package processedcommand

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
)

func (r *Repository) Create(ctx context.Context, commandID, tripID uuid.UUID) error {
	query, args, err := r.builder.
		Insert(processedCommandsTable).
		Columns(commandIDColumn, tripIDColumn).
		Values(commandID, tripID).
		ToSql()
	if err != nil {
		return fmt.Errorf("build create processed command query: %w", err)
	}

	err = r.db.Execute(ctx, func(queryCtx context.Context, executor postgres.Executor) error {
		_, execErr := executor.Exec(queryCtx, query, args...)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("create processed command: %w", err)
	}

	return nil
}
