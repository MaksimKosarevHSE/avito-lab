package listpositions

import (
	"context"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	service positionGetter
}

func New(service positionGetter) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) ListPositions(
	ctx context.Context,
	request *tripv1.ListPositionsRequest,
) (*tripv1.ListPositionsResponse, error) {
	tripID, filter, err := toInput(request)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	positions, err := h.service.GetList(ctx, tripID)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	return toProtoResponse(positions, filter), nil
}
