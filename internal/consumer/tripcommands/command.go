package tripcommands

import (
	"time"

	"github.com/google/uuid"
)

type createTripCommand struct {
	CommandID  uuid.UUID    `json:"command_id"`
	UserID     uuid.UUID    `json:"user_id"`
	DriverID   uuid.UUID    `json:"driver_id"`
	StartPoint *coordinates `json:"start_point"`
	EndPoint   *coordinates `json:"end_point"`
	Price      *int64       `json:"price"`
	IssuedAt   time.Time    `json:"issued_at"`
}

type coordinates struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}
