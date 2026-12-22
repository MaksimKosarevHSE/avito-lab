package addposition

import (
	"context"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	service positionCreator
}

func New(service positionCreator) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) AddPosition(
	ctx context.Context,
	request *tripv1.AddPositionRequest,
) (*tripv1.Position, error) {
	input, err := toInput(request)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	result, err := h.service.Create(ctx, input)
	if err != nil {
		return nil, domainerror.ToProtoError(err)
	}

	return common.ToProtoPosition(result), nil
}
