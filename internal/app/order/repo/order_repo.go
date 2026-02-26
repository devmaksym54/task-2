package repo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"cloud.google.com/go/spanner"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/dawitel/task-2/internal/app/order/domain"
	"github.com/dawitel/task-2/internal/commitplan"
	"github.com/dawitel/task-2/internal/models/m_order"
	"github.com/dawitel/task-2/internal/models/m_outbox"
	"github.com/google/uuid"
)

type OrderRepo struct {
	client *spanner.Client
}

func NewOrderRepo(client *spanner.Client) *OrderRepo {
	return &OrderRepo{client: client}
}

func (r *OrderRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	row, err := r.client.Single().ReadRow(ctx, m_order.TableName, spanner.Key{string(id)}, m_order.Columns())
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	return rowToDomainOrder(row)
}

func (r *OrderRepo) UpdateConditional(order *domain.Order) *commitplan.ConditionalUpdate {
	if order == nil || order.Changes() == nil {
		return nil
	}
	var setParts []string
	params := map[string]interface{}{
		"order_id": string(order.ID()),
		"version":  order.Version(),
	}
	if order.Changes().Dirty(domain.FieldStatus) {
		setParts = append(setParts, "status = @status")
		params["status"] = string(order.Status())
	}
	if order.Changes().Dirty(domain.FieldUpdatedAt) {
		setParts = append(setParts, "updated_at = @updated_at")
		params["updated_at"] = order.UpdatedAt()
	}
	if order.Changes().Dirty(domain.FieldCompletedAt) {
		setParts = append(setParts, "completed_at = @completed_at")
		params["completed_at"] = order.CompletedAt()
	}
	if len(setParts) == 0 {
		return nil
	}
	setParts = append(setParts, "version = version + 1")
	stmt := fmt.Sprintf("UPDATE orders SET %s WHERE order_id = @order_id AND version = @version", strings.Join(setParts, ", "))
	return &commitplan.ConditionalUpdate{Stmt: stmt, Params: params}
}

func (r *OrderRepo) OutboxMuts(order *domain.Order) []*spanner.Mutation {
	if order == nil || order.Events == nil {
		return nil
	}
	var muts []*spanner.Mutation
	for _, event := range order.Events.Events() {
		payload := payloadForEvent(event)
		entry := &m_outbox.Row{
			EventID:     uuid.New().String(),
			EventType:   event.EventType(),
			AggregateID: event.AggregateID(),
			Payload:     payload,
			Status:      "pending",
			CreatedAt:   event.OccurredAt(),
		}
		muts = append(muts, m_outbox.InsertMut(entry))
	}
	return muts
}

func rowToDomainOrder(row *spanner.Row) (*domain.Order, error) {
	var orderID, customerID string
	var totalAmount, version int64
	var status string
	var createdAt, updatedAt, completedAt spanner.NullTime
	if err := row.Columns(&orderID, &customerID, &totalAmount, &status, &version, &createdAt, &updatedAt, &completedAt); err != nil {
		return nil, err
	}
	return domain.RestoreOrder(
		domain.OrderID(orderID),
		domain.CustomerID(customerID),
		totalAmount,
		domain.OrderStatus(status),
		version,
		createdAt.Time,
		updatedAt.Time,
		completedAt.Time,
	), nil
}

func payloadForEvent(event domain.DomainEvent) string {
	if e, ok := event.(*domain.OrderCompletedEvent); ok {
		b, _ := json.Marshal(map[string]interface{}{
			"order_id":     e.OrderID,
			"customer_id":  e.CustomerID,
			"total_amount": e.TotalAmount,
			"completed_at": e.CompletedAt,
		})
		return string(b)
	}
	return "{}"
}
