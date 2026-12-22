package create

import (
	"context"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	service tripCreator
}

func New(service tripCreator) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateTrip(
	ctx context.Context,
	request *tripv1.CreateTripRequest,
) (*tripv1.Trip, error) {
	input, err := toInput(request)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	result, err := h.service.Create(ctx, input)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	return common.ToProtoTrip(result.Trip), nil
}
