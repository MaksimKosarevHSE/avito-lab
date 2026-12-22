package tripgrpc

import (
	"context"

	"google.golang.org/grpc"

	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
)

type createTripHandler interface {
	CreateTrip(context.Context, *tripv1.CreateTripRequest) (*tripv1.Trip, error)
}

type getTripHandler interface {
	GetTrip(context.Context, *tripv1.GetTripRequest) (*tripv1.Trip, error)
}

type finishTripHandler interface {
	FinishTrip(context.Context, *tripv1.FinishTripRequest) (*tripv1.Trip, error)
}

type addPositionHandler interface {
	AddPosition(context.Context, *tripv1.AddPositionRequest) (*tripv1.Position, error)
}

type listPositionsHandler interface {
	ListPositions(context.Context, *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error)
}

type watchPositionsHandler interface {
	WatchTripPositions(
		*tripv1.WatchTripPositionsRequest,
		grpc.ServerStreamingServer[tripv1.Position],
	) error
}

type Server struct {
	tripv1.UnimplementedTripServiceServer

	createTrip     createTripHandler
	getTrip        getTripHandler
	finishTrip     finishTripHandler
	addPosition    addPositionHandler
	listPositions  listPositionsHandler
	watchPositions watchPositionsHandler
}

func New(
	createTrip createTripHandler,
	getTrip getTripHandler,
	finishTrip finishTripHandler,
	addPosition addPositionHandler,
	listPositions listPositionsHandler,
	watchPositions watchPositionsHandler,
) *Server {
	return &Server{
		createTrip:     createTrip,
		getTrip:        getTrip,
		finishTrip:     finishTrip,
		addPosition:    addPosition,
		listPositions:  listPositions,
		watchPositions: watchPositions,
	}
}

func (s *Server) CreateTrip(ctx context.Context, request *tripv1.CreateTripRequest) (*tripv1.Trip, error) {
	return s.createTrip.CreateTrip(ctx, request)
}

func (s *Server) GetTrip(ctx context.Context, request *tripv1.GetTripRequest) (*tripv1.Trip, error) {
	return s.getTrip.GetTrip(ctx, request)
}

func (s *Server) FinishTrip(ctx context.Context, request *tripv1.FinishTripRequest) (*tripv1.Trip, error) {
	return s.finishTrip.FinishTrip(ctx, request)
}

func (s *Server) AddPosition(ctx context.Context, request *tripv1.AddPositionRequest) (*tripv1.Position, error) {
	return s.addPosition.AddPosition(ctx, request)
}

func (s *Server) ListPositions(ctx context.Context, request *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error) {
	return s.listPositions.ListPositions(ctx, request)
}

func (s *Server) WatchTripPositions(request *tripv1.WatchTripPositionsRequest, stream grpc.ServerStreamingServer[tripv1.Position]) error {
	return s.watchPositions.WatchTripPositions(request, stream)
}

var _ tripv1.TripServiceServer = (*Server)(nil)
