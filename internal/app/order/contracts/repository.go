package contracts

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/dawitel/task-2/internal/app/order/domain"
	"github.com/dawitel/task-2/internal/commitplan"
)

type OrderRepository interface {
	Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error)
	UpdateConditional(order *domain.Order) *commitplan.ConditionalUpdate
	OutboxMuts(order *domain.Order) []*spanner.Mutation
}
