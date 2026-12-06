package watchpositions

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

type Handler struct {
	broker PubSubBroker
}

func New(
	broker PubSubBroker,
) *Handler {
	return &Handler{
		broker: broker,
	}
}

func (h *Handler) WatchTripPositions(
	request *tripv1.WatchTripPositionsRequest,
	stream grpc.ServerStreamingServer[tripv1.Position],
) error {
	tripID, err := common.ParseUUID(request.TripId, "tripID")
	if err != nil {
		return domainerror.ToProtoError(err)
	}

	subscription, err := h.broker.Subscribe(tripID)
	if err != nil {
		return status.Error(codes.Internal, "internal server error")
	}
	defer subscription.Cancel()

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case position, ok := <-subscription.Positions():
			if !ok {
				switch subscription.Err() {
				case ErrBufferOverflow:
					return status.Error(codes.ResourceExhausted, "subscriber is too slow")
				case ErrTripFinished:
					return status.Error(codes.FailedPrecondition, "trip finished")
				default:
					return status.Error(codes.Internal, "internal server error")
				}
			}

			if err := stream.Send(common.ToProtoPosition(position)); err != nil {
				return err
			}
		}
	}
}
