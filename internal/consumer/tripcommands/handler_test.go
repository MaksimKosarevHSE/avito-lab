package tripcommands

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	tripcreate "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

func TestHandlerCreatesTripAndStoresCommand(t *testing.T) {
	createdTripID := uuid.New()
	creator := &recordingTripCreator{result: tripcreate.CreateResult{
		Trip: trip.Trip{ID: createdTripID},
	}}
	repository := &commandRepositoryStub{}
	handler := NewHandler(creator, repository, directTxManager{})
	command := validCommand()

	result, err := handler.Handle(context.Background(), command)

	require.NoError(t, err)
	assert.Equal(t, HandleResultOK, result)
	assert.Equal(t, tripcreate.CreateInput{
		UserID:         command.UserID,
		DriverID:       command.DriverID,
		StartLatitude:  *command.StartPoint.Latitude,
		StartLongitude: *command.StartPoint.Longitude,
		EndLatitude:    *command.EndPoint.Latitude,
		EndLongitude:   *command.EndPoint.Longitude,
		Price:          *command.Price,
	}, creator.input)
	assert.Equal(t, command.CommandID, repository.createdCommandID)
	assert.Equal(t, createdTripID, repository.createdTripID)
}

func TestHandlerIgnoresProcessedCommand(t *testing.T) {
	creator := &recordingTripCreator{}
	repository := &commandRepositoryStub{exists: true}
	handler := NewHandler(creator, repository, directTxManager{})

	result, err := handler.Handle(context.Background(), validCommand())

	require.NoError(t, err)
	assert.Equal(t, HandleResultDuplicate, result)
	assert.Zero(t, creator.calls)
	assert.Equal(t, uuid.Nil, repository.createdCommandID)
}

func validCommand() createTripCommand {
	var zeroCoordinate float64
	var zeroPrice int64
	endLatitude, endLongitude := 55.80, 37.70

	return createTripCommand{
		CommandID: uuid.New(),
		UserID:    uuid.New(),
		DriverID:  uuid.New(),
		StartPoint: &coordinates{
			Latitude:  &zeroCoordinate,
			Longitude: &zeroCoordinate,
		},
		EndPoint: &coordinates{
			Latitude:  &endLatitude,
			Longitude: &endLongitude,
		},
		Price:    &zeroPrice,
		IssuedAt: time.Now().UTC(),
	}
}

type recordingTripCreator struct {
	result tripcreate.CreateResult
	input  tripcreate.CreateInput
	calls  int
}

func (c *recordingTripCreator) Create(_ context.Context, input tripcreate.CreateInput) (tripcreate.CreateResult, error) {
	c.calls++
	c.input = input
	return c.result, nil
}

type commandRepositoryStub struct {
	exists           bool
	createdCommandID uuid.UUID
	createdTripID    uuid.UUID
}

func (r *commandRepositoryStub) Find(context.Context, uuid.UUID) (uuid.UUID, bool, error) {
	return uuid.Nil, r.exists, nil
}

func (r *commandRepositoryStub) Create(_ context.Context, commandID, tripID uuid.UUID) error {
	r.createdCommandID = commandID
	r.createdTripID = tripID
	return nil
}

type directTxManager struct{}

func (directTxManager) Do(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
