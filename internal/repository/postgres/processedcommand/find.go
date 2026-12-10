package processedcommand

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
)

func (r *Repository) Find(ctx context.Context, commandID uuid.UUID) (uuid.UUID, bool, error) {
	query, args, err := r.builder.
		Select(tripIDColumn).
		From(processedCommandsTable).
		Where(sq.Eq{commandIDColumn: commandID}).
		ToSql()
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("build find processed command query: %w", err)
	}

	var tripID uuid.UUID
	err = r.db.Execute(ctx, func(queryCtx context.Context, executor postgres.Executor) error {
		return executor.QueryRow(queryCtx, query, args...).Scan(&tripID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("find processed command: %w", err)
	}

	return tripID, true, nil
}
