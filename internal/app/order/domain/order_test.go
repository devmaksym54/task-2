package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOrder(t *testing.T) {
	now := time.Date(2025, 2, 1, 12, 0, 0, 0, time.UTC)
	o := NewOrder(OrderID("ord1"), CustomerID("cust1"), 9999, now)
	require.NotNil(t, o)
	assert.Equal(t, OrderID("ord1"), o.ID())
	assert.Equal(t, CustomerID("cust1"), o.CustomerID())
	assert.Equal(t, int64(9999), o.TotalAmount())
	assert.Equal(t, OrderStatusPending, o.Status())
	assert.Equal(t, int64(1), o.Version())
	assert.True(t, o.CreatedAt().Equal(now))
	assert.True(t, o.UpdatedAt().Equal(now))
	assert.NotNil(t, o.Changes())
	assert.NotNil(t, o.Events)
	assert.Len(t, o.Events.Events(), 0)
}

func TestRestoreOrder(t *testing.T) {
	created := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	o := RestoreOrder(OrderID("ord2"), CustomerID("cust2"), 5000, OrderStatusConfirmed, 2, created, updated, time.Time{})
	require.NotNil(t, o)
	assert.Equal(t, OrderID("ord2"), o.ID())
	assert.Equal(t, CustomerID("cust2"), o.CustomerID())
	assert.Equal(t, int64(5000), o.TotalAmount())
	assert.Equal(t, OrderStatusConfirmed, o.Status())
	assert.Equal(t, int64(2), o.Version())
	assert.True(t, o.CreatedAt().Equal(created))
	assert.True(t, o.UpdatedAt().Equal(updated))
	assert.True(t, o.CompletedAt().IsZero())
	assert.NotNil(t, o.Changes())
	assert.NotNil(t, o.Events)
	assert.Len(t, o.Events.Events(), 0)
}

func TestOrder_Complete_fromPending(t *testing.T) {
	now := time.Now()
	o := RestoreOrder(OrderID("ord1"), CustomerID("cust1"), 1000, OrderStatusPending, 1, now.Add(-time.Hour), now.Add(-time.Hour), time.Time{})
	err := o.Complete(now)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusCompleted, o.Status())
	assert.True(t, o.CompletedAt().Equal(now))
	assert.True(t, o.UpdatedAt().Equal(now))
	assert.True(t, o.Changes().Dirty(FieldStatus))
	assert.True(t, o.Changes().Dirty(FieldCompletedAt))
	assert.True(t, o.Changes().Dirty(FieldUpdatedAt))
	events := o.Events.Events()
	require.Len(t, events, 1)
	ev, ok := events[0].(*OrderCompletedEvent)
	require.True(t, ok)
	assert.Equal(t, "ord1", ev.OrderID)
	assert.Equal(t, "cust1", ev.CustomerID)
	assert.Equal(t, int64(1000), ev.TotalAmount)
	assert.True(t, ev.CompletedAt.Equal(now))
}

func TestOrder_Complete_fromConfirmed(t *testing.T) {
	now := time.Now()
	o := RestoreOrder(OrderID("ord1"), CustomerID("cust1"), 2000, OrderStatusConfirmed, 1, now.Add(-time.Hour), now.Add(-time.Hour), time.Time{})
	err := o.Complete(now)
	require.NoError(t, err)
	assert.Equal(t, OrderStatusCompleted, o.Status())
	events := o.Events.Events()
	require.Len(t, events, 1)
	assert.Equal(t, "order.completed", o.Events.Events()[0].EventType())
}

func TestOrder_Complete_invalidAlreadyCompleted(t *testing.T) {
	now := time.Now()
	o := RestoreOrder(OrderID("ord1"), CustomerID("cust1"), 1000, OrderStatusCompleted, 1, now, now, now)
	err := o.Complete(now)
	assert.ErrorIs(t, err, ErrInvalidTransition)
	assert.Equal(t, OrderStatusCompleted, o.Status())
	assert.Len(t, o.Events.Events(), 0)
}

func TestOrder_Complete_invalidCancelled(t *testing.T) {
	now := time.Now()
	o := RestoreOrder(OrderID("ord1"), CustomerID("cust1"), 1000, OrderStatusCancelled, 1, now, now, time.Time{})
	err := o.Complete(now)
	assert.ErrorIs(t, err, ErrInvalidTransition)
	assert.Equal(t, OrderStatusCancelled, o.Status())
	assert.Len(t, o.Events.Events(), 0)
}

func TestOrder_Complete_nilOrder(t *testing.T) {
	var o *Order
	err := o.Complete(time.Now())
	assert.ErrorIs(t, err, ErrInvalidOrder)
}
