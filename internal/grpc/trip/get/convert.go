package get

import (
	"github.com/google/uuid"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
)

func toTripID(request *tripv1.GetTripRequest) (uuid.UUID, error) {
	return common.ParseUUID(request.GetTripId(), "trip_id")
}
