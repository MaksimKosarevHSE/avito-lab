package addposition

import (
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
	createuc "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/position/create"
)

func toInput(request *tripv1.AddPositionRequest) (createuc.Input, error) {
	tripID, err := common.ParseUUID(request.GetTripId(), "trip_id")
	if err != nil {
		return createuc.Input{}, err
	}

	coordinates := request.GetCoordinates()
	if coordinates == nil {
		return createuc.Input{}, domainerror.NewValidationError("coordinates is required")
	}
	recordedAt, err := common.RequiredTimestamp(request.GetRecordedAt(), "recorded_at")
	if err != nil {
		return createuc.Input{}, err
	}

	return createuc.Input{
		TripID:     tripID,
		Latitude:   coordinates.GetLatitude(),
		Longitude:  coordinates.GetLongitude(),
		RecordedAt: recordedAt,
	}, nil
}
