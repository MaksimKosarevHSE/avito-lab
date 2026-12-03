package listpositions

import (
	"time"

	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type filters struct {
	from  *time.Time
	to    *time.Time
	limit int
}

func toInput(request *tripv1.ListPositionsRequest) (uuid.UUID, filters, error) {
	tripID, err := common.ParseUUID(request.GetTripId(), "trip_id")
	if err != nil {
		return uuid.Nil, filters{}, err
	}
	from, err := common.OptionalTimestamp(request.GetFrom(), "from")
	if err != nil {
		return uuid.Nil, filters{}, err
	}
	to, err := common.OptionalTimestamp(request.GetTo(), "to")
	if err != nil {
		return uuid.Nil, filters{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return uuid.Nil, filters{}, domainerror.NewValidationError(
			"from must be earlier than or equal to to",
		)
	}
	if request.GetLimit() < 0 {
		return uuid.Nil, filters{}, domainerror.NewValidationError(
			"limit must be greater than or equal to zero",
		)
	}

	return tripID, filters{
		from:  from,
		to:    to,
		limit: int(request.GetLimit()),
	}, nil
}

func toProtoResponse(
	positions []position.Position,
	filter filters,
) *tripv1.ListPositionsResponse {
	result := &tripv1.ListPositionsResponse{
		Positions: make([]*tripv1.Position, 0, len(positions)),
	}

	for _, value := range positions {
		if filter.from != nil && value.RecordedAt.Before(*filter.from) {
			continue
		}
		if filter.to != nil && value.RecordedAt.After(*filter.to) {
			continue
		}
		if filter.limit > 0 && len(result.Positions) >= filter.limit {
			break
		}

		result.Positions = append(result.Positions, common.ToProtoPosition(value))
	}

	return result
}
