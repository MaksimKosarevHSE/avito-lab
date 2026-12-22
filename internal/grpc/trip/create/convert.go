package create

import (
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
	createuc "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

func toInput(request *tripv1.CreateTripRequest) (createuc.CreateInput, error) {
	userID, err := common.ParseUUID(request.GetUserId(), "user_id")
	if err != nil {
		return createuc.CreateInput{}, err
	}
	driverID, err := common.ParseUUID(request.GetDriverId(), "driver_id")
	if err != nil {
		return createuc.CreateInput{}, err
	}

	startPoint := request.GetStartPoint()
	if startPoint == nil {
		return createuc.CreateInput{}, domainerror.NewValidationError("start_point is required")
	}
	endPoint := request.GetEndPoint()
	if endPoint == nil {
		return createuc.CreateInput{}, domainerror.NewValidationError("end_point is required")
	}

	return createuc.CreateInput{
		UserID:         userID,
		DriverID:       driverID,
		StartLatitude:  startPoint.GetLatitude(),
		StartLongitude: startPoint.GetLongitude(),
		EndLatitude:    endPoint.GetLatitude(),
		EndLongitude:   endPoint.GetLongitude(),
		Price:          request.GetPrice(),
	}, nil
}
