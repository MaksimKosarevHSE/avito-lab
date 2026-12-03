package common_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domaintrip "github.com/MaksimKosarevHSE/avito-lab/internal/domain/trip"
	"github.com/MaksimKosarevHSE/avito-lab/internal/grpc/common"
)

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
