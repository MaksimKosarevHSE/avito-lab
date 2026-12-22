package finish

import (
	"context"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	service tripFinisher
}

func New(service tripFinisher) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) FinishTrip(
	ctx context.Context,
	request *tripv1.FinishTripRequest,
) (*tripv1.Trip, error) {
	tripID, err := toTripID(request)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	result, err := h.service.Finish(ctx, tripID)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	return common.ToProtoTrip(result), nil
}
