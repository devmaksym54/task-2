package domain

import "time"

type OrderID string
type CustomerID string

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type Order struct {
	id          OrderID
	customerID  CustomerID
	totalAmount int64
	status      OrderStatus
	version     int64
	createdAt   time.Time
	updatedAt   time.Time
	completedAt time.Time
	changes     *ChangeTracker
	Events      EventRaiser
}

func NewOrder(id OrderID, customerID CustomerID, totalAmount int64, now time.Time) *Order {
	changes := NewChangeTracker()
	return &Order{
		id:          id,
		customerID:  customerID,
		totalAmount: totalAmount,
		status:      OrderStatusPending,
		version:     1,
		createdAt:   now,
		updatedAt:   now,
		changes:     changes,
		Events:      NewEventRaiser(),
	}
}

func RestoreOrder(id OrderID, customerID CustomerID, totalAmount int64, status OrderStatus, version int64, createdAt, updatedAt, completedAt time.Time) *Order {
	return &Order{
		id:          id,
		customerID:  customerID,
		totalAmount: totalAmount,
		status:      status,
		version:     version,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		completedAt: completedAt,
		changes:     NewChangeTracker(),
		Events:      NewEventRaiser(),
	}
}

func (o *Order) ID() OrderID {
	if o == nil {
		return ""
	}
	return o.id
}

func (o *Order) CustomerID() CustomerID {
	if o == nil {
		return ""
	}
	return o.customerID
}

func (o *Order) TotalAmount() int64 {
	if o == nil {
		return 0
	}
	return o.totalAmount
}

func (o *Order) Status() OrderStatus {
	if o == nil {
		return ""
	}
	return o.status
}

func (o *Order) Version() int64 {
	if o == nil {
		return 0
	}
	return o.version
}

func (o *Order) CreatedAt() time.Time {
	if o == nil {
		return time.Time{}
	}
	return o.createdAt
}

func (o *Order) UpdatedAt() time.Time {
	if o == nil {
		return time.Time{}
	}
	return o.updatedAt
}

func (o *Order) CompletedAt() time.Time {
	if o == nil {
		return time.Time{}
	}
	return o.completedAt
}

func (o *Order) Changes() *ChangeTracker {
	if o == nil {
		return nil
	}
	return o.changes
}

func (o *Order) Complete(now time.Time) error {
	if o == nil {
		return ErrInvalidOrder
	}
	if o.status != OrderStatusPending && o.status != OrderStatusConfirmed {
		return ErrInvalidTransition
	}
	o.status = OrderStatusCompleted
	o.completedAt = now
	o.updatedAt = now
	o.changes.MarkDirty(FieldStatus)
	o.changes.MarkDirty(FieldCompletedAt)
	o.changes.MarkDirty(FieldUpdatedAt)
	o.Events.Raise(&OrderCompletedEvent{
		OrderID:     string(o.id),
		CustomerID:  string(o.customerID),
		TotalAmount: o.totalAmount,
		CompletedAt: now,
	})
	return nil
}
