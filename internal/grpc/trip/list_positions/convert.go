package listpositions

import (
	"github.com/google/uuid"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

func toInput(request *tripv1.ListPositionsRequest) (uuid.UUID, position.ListFilter, error) {
	tripID, err := common.ParseUUID(request.GetTripId(), "trip_id")
	if err != nil {
		return uuid.Nil, position.ListFilter{}, err
	}
	from, err := common.OptionalTimestamp(request.GetFrom(), "from")
	if err != nil {
		return uuid.Nil, position.ListFilter{}, err
	}
	to, err := common.OptionalTimestamp(request.GetTo(), "to")
	if err != nil {
		return uuid.Nil, position.ListFilter{}, err
	}
	if from != nil && to != nil && from.After(*to) {
		return uuid.Nil, position.ListFilter{}, domainerror.NewValidationError(
			"from must be earlier than or equal to to",
		)
	}
	limit := request.GetLimit()
	if limit < 0 {
		return uuid.Nil, position.ListFilter{}, domainerror.NewValidationError(
			"limit must be greater than or equal to zero",
		)
	}

	return tripID, position.ListFilter{
		From:  from,
		To:    to,
		Limit: uint64(limit),
	}, nil
}

func toProtoResponse(positions []position.Position) *tripv1.ListPositionsResponse {
	result := &tripv1.ListPositionsResponse{
		Positions: make([]*tripv1.Position, 0, len(positions)),
	}

	for _, value := range positions {
		result.Positions = append(result.Positions, common.ToProtoPosition(value))
	}

	return result
}
