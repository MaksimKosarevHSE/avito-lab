package position

import (
	"context"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	"github.com/MaksimKosarevHSE/avito-lab/internal/infra/postgres"
)

func (r *Repository) GetListByTripID(ctx context.Context, tripID uuid.UUID, filter position.ListFilter) ([]position.Position, error) {
	builder := r.builder.
		Select(positionColumns...).
		From(positionsTable).
		Where(squirrel.Eq{tripIDColumn: tripID}).
		OrderBy(
			recordedAtColumn+" ASC",
			idColumn+" ASC",
		)
	if filter.From != nil {
		from := filter.From.Truncate(time.Microsecond)
		if from.Before(*filter.From) {
			from = from.Add(time.Microsecond)
		}
		builder = builder.Where(squirrel.GtOrEq{recordedAtColumn: from})
	}
	if filter.To != nil {
		builder = builder.Where(squirrel.LtOrEq{recordedAtColumn: filter.To.Truncate(time.Microsecond)})
	}
	if filter.Limit > 0 {
		builder = builder.Limit(filter.Limit)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list positions query: %w", err)
	}

	result := make([]position.Position, 0)

	err = r.db.Execute(ctx, func(queryCtx context.Context, executor postgres.Executor) error {
		rows, queryErr := executor.Query(queryCtx, query, args...)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			value, scanErr := scanPosition(rows)
			if scanErr != nil {
				return scanErr
			}
			result = append(result, value)
		}

		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("list positions: %w", err)
	}
	return result, nil
}
