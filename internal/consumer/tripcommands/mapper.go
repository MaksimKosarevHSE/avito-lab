package tripcommands

import (
	"encoding/json"
)

func DecodeCreateTripCommand(data []byte) (createTripCommand, error) {
	var command createTripCommand
	if err := json.Unmarshal(data, &command); err != nil {
		return createTripCommand{}, err
	}

	return command, nil
}
