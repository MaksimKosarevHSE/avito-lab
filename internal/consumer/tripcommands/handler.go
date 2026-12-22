package tripcommands

import (
	"context"
	"errors"

	"github.com/google/uuid"

	tripcreate "github.com/MaksimKosarevHSE/avito-lab/internal/usecase/trip/create"
)

type HandleResult string

const (
	HandleResultOK        HandleResult = "ok"
	HandleResultDuplicate HandleResult = "duplicate"
)

type Handler struct {
	tripCreator       tripCreator
	commandRepository processedCommandRepository
	txManager         txManager
}

func NewHandler(tripCreator tripCreator, commandRepository processedCommandRepository, txManager txManager) *Handler {
	return &Handler{
		tripCreator:       tripCreator,
		commandRepository: commandRepository,
		txManager:         txManager,
	}
}

func (h *Handler) Handle(ctx context.Context, command createTripCommand) (HandleResult, error) {
	input, err := toCreateInput(command)
	if err != nil {
		return "", err
	}

	handleResult := HandleResultOK
	err = h.txManager.Do(ctx, func(ctx context.Context) error {
		_, exists, err := h.commandRepository.Find(ctx, command.CommandID)
		if err != nil {
			return err
		}
		if exists {
			handleResult = HandleResultDuplicate
			return nil
		}

		createdTrip, err := h.tripCreator.Create(ctx, input)
		if err != nil {
			return err
		}

		err = h.commandRepository.Create(ctx, command.CommandID, createdTrip.Trip.ID)
		return err
	})

	return handleResult, err
}

func toCreateInput(command createTripCommand) (tripcreate.CreateInput, error) {
	switch {
	case command.CommandID == uuid.Nil:
		return tripcreate.CreateInput{}, errors.New("command_id is required")

	case command.UserID == uuid.Nil:
		return tripcreate.CreateInput{}, errors.New("user_id is required")

	case command.DriverID == uuid.Nil:
		return tripcreate.CreateInput{}, errors.New("driver_id is required")

	case command.StartPoint == nil:
		return tripcreate.CreateInput{}, errors.New("start_point is required")
	case command.StartPoint.Latitude == nil:
		return tripcreate.CreateInput{}, errors.New("start_point.latitude is required")
	case command.StartPoint.Longitude == nil:
		return tripcreate.CreateInput{}, errors.New("start_point.longitude is required")

	case command.EndPoint == nil:
		return tripcreate.CreateInput{}, errors.New("end_point is required")
	case command.EndPoint.Latitude == nil:
		return tripcreate.CreateInput{}, errors.New("end_point.latitude is required")
	case command.EndPoint.Longitude == nil:
		return tripcreate.CreateInput{}, errors.New("end_point.longitude is required")

	case command.Price == nil:
		return tripcreate.CreateInput{}, errors.New("price is required")

	case command.IssuedAt.IsZero():
		return tripcreate.CreateInput{}, errors.New("issued_at is required")
	}

	return tripcreate.CreateInput{
		UserID:         command.UserID,
		DriverID:       command.DriverID,
		StartLatitude:  *command.StartPoint.Latitude,
		StartLongitude: *command.StartPoint.Longitude,
		EndLatitude:    *command.EndPoint.Latitude,
		EndLongitude:   *command.EndPoint.Longitude,
		Price:          *command.Price,
	}, nil
}
