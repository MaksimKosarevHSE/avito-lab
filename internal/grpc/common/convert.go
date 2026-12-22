package common

import (
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	tripv1 "github.com/MaksimKosarevHSE/avito-lab/internal/generated/trip/v1"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/domainerror"
)

func ToProtoStatus(status domaintrip.Status) tripv1.Trip_TripStatus {
	switch status {
	case domaintrip.StatusActive:
		return tripv1.Trip_TRIP_STATUS_ACTIVE
	case domaintrip.StatusCompleted:
		return tripv1.Trip_TRIP_STATUS_COMPLETED
	default:
		return tripv1.Trip_TRIP_STATUS_UNSPECIFIED
	}
}

func ToProtoTrip(value domaintrip.Trip) *tripv1.Trip {
	result := &tripv1.Trip{
		Id:       value.ID.String(),
		UserId:   value.UserID.String(),
		DriverId: value.DriverID.String(),
		StartPoint: &tripv1.Coordinates{
			Latitude:  value.StartLatitude,
			Longitude: value.StartLongitude,
		},
		EndPoint: &tripv1.Coordinates{
			Latitude:  value.EndLatitude,
			Longitude: value.EndLongitude,
		},
		Price:     value.Price,
		Status:    ToProtoStatus(value.Status),
		StartedAt: timestamppb.New(value.StartedAt),
	}

	if value.FinishedAt != nil {
		result.FinishedAt = timestamppb.New(*value.FinishedAt)
	}
	if value.LastPositionAt != nil {
		result.LastPositionAt = timestamppb.New(*value.LastPositionAt)
	}

	return result
}

func ToProtoPosition(value position.Position) *tripv1.Position {
	return &tripv1.Position{
		Id:     value.ID,
		TripId: value.TripID.String(),
		Coordinates: &tripv1.Coordinates{
			Latitude:  value.Latitude,
			Longitude: value.Longitude,
		},
		RecordedAt: timestamppb.New(value.RecordedAt),
	}
}

func ParseUUID(value, field string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil {
		return uuid.Nil, domainerror.NewValidationError(field + " must be a valid UUID")
	}

	return parsed, nil
}

func RequiredTimestamp(
	value *timestamppb.Timestamp,
	field string,
) (time.Time, error) {
	if value == nil {
		return time.Time{}, domainerror.NewValidationError(field + " is required")
	}
	if err := value.CheckValid(); err != nil {
		return time.Time{}, domainerror.NewValidationError(field + " must be a valid timestamp")
	}

	return value.AsTime(), nil
}

func OptionalTimestamp(
	value *timestamppb.Timestamp,
	field string,
) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	if err := value.CheckValid(); err != nil {
		return nil, domainerror.NewValidationError(field + " must be a valid timestamp")
	}

	parsed := value.AsTime()
	return &parsed, nil
}
