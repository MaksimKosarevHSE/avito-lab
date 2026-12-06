package common_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	domainposition "github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
)

func TestToProtoTrip(t *testing.T) {
	t.Parallel()

	tripID := uuid.New()
	userID := uuid.New()
	driverID := uuid.New()
	startedAt := time.Date(2026, time.December, 6, 10, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(time.Hour)
	lastPositionAt := startedAt.Add(30 * time.Minute)

	result := common.ToProtoTrip(domaintrip.Trip{
		ID:             tripID,
		UserID:         userID,
		DriverID:       driverID,
		StartLatitude:  55.75,
		StartLongitude: 37.62,
		EndLatitude:    55.80,
		EndLongitude:   37.70,
		Price:          1000,
		Status:         domaintrip.StatusCompleted,
		StartedAt:      startedAt,
		FinishedAt:     &finishedAt,
		LastPositionAt: &lastPositionAt,
	})

	assert.Equal(t, tripID.String(), result.GetId())
	assert.Equal(t, userID.String(), result.GetUserId())
	assert.Equal(t, driverID.String(), result.GetDriverId())
	assert.Equal(t, 55.75, result.GetStartPoint().GetLatitude())
	assert.Equal(t, 37.70, result.GetEndPoint().GetLongitude())
	assert.Equal(t, int64(1000), result.GetPrice())
	assert.Equal(t, startedAt, result.GetStartedAt().AsTime())
	assert.Equal(t, finishedAt, result.GetFinishedAt().AsTime())
	assert.Equal(t, lastPositionAt, result.GetLastPositionAt().AsTime())
}

func TestToProtoPosition(t *testing.T) {
	t.Parallel()

	tripID := uuid.New()
	recordedAt := time.Date(2026, time.December, 6, 11, 0, 0, 0, time.UTC)

	result := common.ToProtoPosition(domainposition.Position{
		ID:         42,
		TripID:     tripID,
		Latitude:   55.75,
		Longitude:  37.62,
		RecordedAt: recordedAt,
	})

	assert.Equal(t, int64(42), result.GetId())
	assert.Equal(t, tripID.String(), result.GetTripId())
	assert.Equal(t, 55.75, result.GetCoordinates().GetLatitude())
	assert.Equal(t, 37.62, result.GetCoordinates().GetLongitude())
	assert.Equal(t, recordedAt, result.GetRecordedAt().AsTime())
}

func TestToProtoTrip_HandlesEmptyTimes(t *testing.T) {
	t.Parallel()

	result := common.ToProtoTrip(domaintrip.Trip{
		Status: domaintrip.StatusActive,
	})

	require.NotNil(t, result.GetStartedAt())
	assert.True(t, result.GetStartedAt().AsTime().Equal(time.Time{}))
	assert.Nil(t, result.GetFinishedAt())
	assert.Nil(t, result.GetLastPositionAt())
}

func TestTimestampConversion(t *testing.T) {
	t.Parallel()

	zeroTimestamp := timestamppb.New(time.Time{})
	parsed, err := common.RequiredTimestamp(zeroTimestamp, "recorded_at")
	require.NoError(t, err)
	assert.Equal(t, time.Time{}, parsed)

	optional, err := common.OptionalTimestamp(nil, "from")
	require.NoError(t, err)
	assert.Nil(t, optional)
}
