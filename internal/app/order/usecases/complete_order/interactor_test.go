package complete_order

import (
	"context"
	"errors"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/dawitel/task-2/internal/app/order/domain"
	"github.com/dawitel/task-2/internal/commitplan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeOrderRepo struct {
	order          *domain.Order
	retrieveErr    error
	updateCond     *commitplan.ConditionalUpdate
	outboxMuts     []*spanner.Mutation
	retrieveCalled bool
}

func (f *fakeOrderRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	f.retrieveCalled = true
	if f.retrieveErr != nil {
		return nil, f.retrieveErr
	}
	return f.order, nil
}

func (f *fakeOrderRepo) UpdateConditional(order *domain.Order) *commitplan.ConditionalUpdate {
	return f.updateCond
}

func (f *fakeOrderRepo) OutboxMuts(order *domain.Order) []*spanner.Mutation {
	return f.outboxMuts
}

type fakeApplier struct {
	plan        *commitplan.Plan
	applyErr    error
	applyCalled bool
}

func (f *fakeApplier) Apply(ctx context.Context, plan *commitplan.Plan) error {
	f.plan = plan
	f.applyCalled = true
	return f.applyErr
}

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

func TestCompleteOrder_Success(t *testing.T) {
	now := time.Now()
	order := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		9999,
		domain.OrderStatusConfirmed,
		1,
		now.Add(-time.Hour),
		now.Add(-time.Hour),
		time.Time{},
	)
	repo := &fakeOrderRepo{
		order:      order,
		updateCond: &commitplan.ConditionalUpdate{Stmt: "UPDATE orders SET status = @status WHERE order_id = @order_id AND version = @version", Params: map[string]interface{}{}},
		outboxMuts: []*spanner.Mutation{spanner.InsertMap("outbox_events", map[string]interface{}{"event_id": "e1"})},
	}
	applier := &fakeApplier{}
	clock := fixedClock{t: now}
	it := New(repo, applier, clock)
	err := it.Execute(context.Background(), Request{OrderID: domain.OrderID("ord1")})
	require.NoError(t, err)
	require.True(t, repo.retrieveCalled)
	require.NotNil(t, applier.plan)
	assert.Equal(t, domain.OrderStatusCompleted, order.Status())
	assert.Len(t, applier.plan.ConditionalUpdates(), 1)
	assert.GreaterOrEqual(t, len(applier.plan.Mutations()), 1)
}

func TestCompleteOrder_RetrieveError(t *testing.T) {
	repo := &fakeOrderRepo{retrieveErr: errors.New("not found")}
	applier := &fakeApplier{}
	it := New(repo, applier, fixedClock{t: time.Now()})
	err := it.Execute(context.Background(), Request{OrderID: domain.OrderID("ord1")})
	assert.Error(t, err)
}

func TestCompleteOrder_CompleteError(t *testing.T) {
	now := time.Now()
	order := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		9999,
		domain.OrderStatusCompleted,
		1,
		now,
		now,
		now,
	)
	repo := &fakeOrderRepo{order: order}
	applier := &fakeApplier{}
	it := New(repo, applier, fixedClock{t: now})
	err := it.Execute(context.Background(), Request{OrderID: domain.OrderID("ord1")})
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidTransition)
	assert.False(t, applier.applyCalled)
}

func TestCompleteOrder_ApplyError(t *testing.T) {
	now := time.Now()
	order := domain.RestoreOrder(
		domain.OrderID("ord1"),
		domain.CustomerID("cust1"),
		9999,
		domain.OrderStatusConfirmed,
		1,
		now,
		now,
		time.Time{},
	)
	applyErr := errors.New("tx failed")
	repo := &fakeOrderRepo{
		order:      order,
		updateCond: &commitplan.ConditionalUpdate{Stmt: "UPDATE orders SET status = @status", Params: map[string]interface{}{}},
		outboxMuts: []*spanner.Mutation{spanner.InsertMap("outbox_events", map[string]interface{}{"event_id": "e1"})},
	}
	applier := &fakeApplier{applyErr: applyErr}
	it := New(repo, applier, fixedClock{t: now})
	err := it.Execute(context.Background(), Request{OrderID: domain.OrderID("ord1")})
	require.Error(t, err)
	assert.Equal(t, applyErr, err)
	assert.True(t, applier.applyCalled)
}
