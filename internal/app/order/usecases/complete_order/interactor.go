package complete_order

import (
	"context"

	"github.com/dawitel/task-2/internal/app/order/contracts"
	"github.com/dawitel/task-2/internal/app/order/domain"
	"github.com/dawitel/task-2/internal/commitplan"
	"github.com/dawitel/task-2/internal/pkg/clock"
)

type Request struct {
	OrderID domain.OrderID
}

type Interactor struct {
	repo   contracts.OrderRepository
	applier commitplan.Applier
	clock  clock.Clock
}

func New(repo contracts.OrderRepository, applier commitplan.Applier, c clock.Clock) *Interactor {
	return &Interactor{repo: repo, applier: applier, clock: c}
}

func (it *Interactor) Execute(ctx context.Context, req Request) error {
	order, err := it.repo.Retrieve(ctx, req.OrderID)
	if err != nil {
		return err
	}
	now := it.clock.Now()
	if err := order.Complete(now); err != nil {
		return err
	}
	plan := commitplan.NewPlan()
	if cu := it.repo.UpdateConditional(order); cu != nil {
		plan.AddConditionalUpdate(cu.Stmt, cu.Params)
	}
	for _, mut := range it.repo.OutboxMuts(order) {
		if mut != nil {
			plan.Add(mut)
		}
	}
	return it.applier.Apply(ctx, plan)
}
