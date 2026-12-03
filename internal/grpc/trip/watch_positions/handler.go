package watchpositions

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
)

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

func (*Handler) WatchTripPositions(
	*tripv1.WatchTripPositionsRequest,
	grpc.ServerStreamingServer[tripv1.Position],
) error {
	return status.Error(codes.Unimplemented, "method WatchTripPositions not implemented")
}
