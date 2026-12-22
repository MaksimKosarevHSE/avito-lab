package tripevents

import (
	"errors"
	"time"

	"github.com/google/uuid"

	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
)

func NewTripCompletedEvent(value domaintrip.Trip, eventID uuid.UUID, occurredAt time.Time) (TripCompletedEvent, error) {
	if value.FinishedAt == nil {
		return TripCompletedEvent{}, errors.New("completed trip has no finished_at")
	}

	return TripCompletedEvent{
		EventID:    eventID,
		EventType:  EventTypeTripCompleted,
		TripID:     value.ID,
		UserID:     value.UserID,
		DriverID:   value.DriverID,
		Price:      value.Price,
		StartedAt:  value.StartedAt.UTC(),
		FinishedAt: value.FinishedAt.UTC(),
		OccurredAt: occurredAt.UTC(),
	}, nil
}
