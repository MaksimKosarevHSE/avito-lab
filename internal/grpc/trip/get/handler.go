package get

import (
	"context"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	service tripGetter
}

func New(service tripGetter) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetTrip(
	ctx context.Context,
	request *tripv1.GetTripRequest,
) (*tripv1.Trip, error) {
	tripID, err := toTripID(request)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	result, err := h.service.Get(ctx, tripID)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	return common.ToProtoTrip(result), nil
}
