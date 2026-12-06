package position_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	domainposition "github.com/MaksimKosarevHSE/avito-lab/internal/domain/position"
	positionstream "github.com/MaksimKosarevHSE/avito-lab/internal/stream/position"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func TestSimplePubSubBroker_PublishesToEverySubscriber(t *testing.T) {
	t.Parallel()

	broker := positionstream.NewSimplePubSubBroker(1)
	t.Cleanup(broker.Close)

	tripID := uuid.New()
	firstSubscriber, err := broker.Subscribe(tripID)
	require.NoError(t, err)
	secondSubscriber, err := broker.Subscribe(tripID)
	require.NoError(t, err)

	want := domainposition.Position{ID: 1, TripID: tripID}
	require.NoError(t, broker.Publish(want))

	assert.Equal(t, want, <-firstSubscriber.Positions())
	assert.Equal(t, want, <-secondSubscriber.Positions())
}

func TestSimplePubSubBroker_ClosesSubscriptionWhenTripFinishes(t *testing.T) {
	t.Parallel()

	broker := positionstream.NewSimplePubSubBroker(1)
	t.Cleanup(broker.Close)

	tripID := uuid.New()
	subscription, err := broker.Subscribe(tripID)
	require.NoError(t, err)

	broker.FinishTrip(tripID)

	_, open := <-subscription.Positions()
	assert.False(t, open)
	assert.NoError(t, subscription.Err())
}

func TestSimplePubSubBroker_DisconnectsSlowSubscriber(t *testing.T) {
	t.Parallel()

	broker := positionstream.NewSimplePubSubBroker(1)
	t.Cleanup(broker.Close)

	tripID := uuid.New()
	slowSubscriber, err := broker.Subscribe(tripID)
	require.NoError(t, err)
	fastSubscriber, err := broker.Subscribe(tripID)
	require.NoError(t, err)

	firstPosition := domainposition.Position{ID: 1, TripID: tripID}
	secondPosition := domainposition.Position{ID: 2, TripID: tripID}

	require.NoError(t, broker.Publish(firstPosition))
	assert.Equal(t, firstPosition, <-fastSubscriber.Positions())

	require.NoError(t, broker.Publish(secondPosition))
	assert.Equal(t, secondPosition, <-fastSubscriber.Positions())

	assert.ErrorIs(t, slowSubscriber.Err(), positionstream.ErrBufferOverflow)
	assert.Equal(t, firstPosition, <-slowSubscriber.Positions())
	_, open := <-slowSubscriber.Positions()
	assert.False(t, open)
}
