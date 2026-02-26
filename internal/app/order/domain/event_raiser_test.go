package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEventRaiser(t *testing.T) {
	e := NewEventRaiser()
	require.NotNil(t, e)
	events := e.Events()
	assert.NotNil(t, events)
	assert.Len(t, events, 0)
}

func TestEventRaiser_Raise_and_Events(t *testing.T) {
	e := NewEventRaiser()
	ev1 := &OrderCompletedEvent{OrderID: "1", CompletedAt: time.Now()}
	ev2 := &OrderCompletedEvent{OrderID: "2", CompletedAt: time.Now()}
	e.Raise(ev1)
	e.Raise(ev2)
	events := e.Events()
	require.Len(t, events, 2)
	assert.Equal(t, "1", events[0].AggregateID())
	assert.Equal(t, "2", events[1].AggregateID())
}

func TestEventRaiser_Raise_nil(t *testing.T) {
	e := NewEventRaiser()
	e.Raise(nil)
	assert.Len(t, e.Events(), 0)
}

func TestEventRaiser_Events_nilReceiver(t *testing.T) {
	var e *eventRaiser
	assert.Nil(t, e.Events())
}
