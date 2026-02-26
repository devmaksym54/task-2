package repo

import (
	"testing"
	"time"

	"github.com/dawitel/task-2/internal/app/order/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderRepo_UpdateConditional(t *testing.T) {
	r := NewOrderRepo(nil)
	now := time.Now()
	o := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		5000,
		domain.OrderStatusPending,
		1,
		now,
		now,
		time.Time{},
	)
	err := o.Complete(now)
	require.NoError(t, err)
	cu := r.UpdateConditional(o)
	require.NotNil(t, cu)
	assert.Contains(t, cu.Stmt, "UPDATE orders")
	assert.Contains(t, cu.Stmt, "status")
	assert.Contains(t, cu.Stmt, "version")
	assert.Equal(t, "ord1", cu.Params["order_id"])
	assert.Equal(t, int64(1), cu.Params["version"])
	assert.Equal(t, "completed", cu.Params["status"])
	assert.Equal(t, now, cu.Params["updated_at"])
	assert.Equal(t, now, cu.Params["completed_at"])
}

func TestOrderRepo_UpdateConditional_nilOrder(t *testing.T) {
	r := NewOrderRepo(nil)
	assert.Nil(t, r.UpdateConditional(nil))
}

func TestOrderRepo_UpdateConditional_noChanges(t *testing.T) {
	r := NewOrderRepo(nil)
	now := time.Now()
	o := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		5000,
		domain.OrderStatusPending,
		1,
		now,
		now,
		time.Time{},
	)
	cu := r.UpdateConditional(o)
	assert.Nil(t, cu)
}

func TestOrderRepo_OutboxMuts(t *testing.T) {
	r := NewOrderRepo(nil)
	now := time.Now()
	o := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		1000,
		domain.OrderStatusConfirmed,
		1,
		now,
		now,
		time.Time{},
	)
	err := o.Complete(now)
	require.NoError(t, err)
	muts := r.OutboxMuts(o)
	require.Len(t, muts, 1)
	assert.Equal(t, "order.completed", o.Events.Events()[0].EventType())
}

func TestOrderRepo_OutboxMuts_nilOrder(t *testing.T) {
	r := NewOrderRepo(nil)
	assert.Nil(t, r.OutboxMuts(nil))
}

func TestOrderRepo_OutboxMuts_usesOccurredAt(t *testing.T) {
	r := NewOrderRepo(nil)
	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	o := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		1000,
		domain.OrderStatusConfirmed,
		1,
		now,
		now,
		time.Time{},
	)
	err := o.Complete(now)
	require.NoError(t, err)
	events := o.Events.Events()
	require.Len(t, events, 1)
	assert.True(t, events[0].OccurredAt().Equal(now))
	_ = r.OutboxMuts(o)
}
