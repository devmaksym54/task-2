package domain

import "time"

type DomainEvent interface {
	EventType() string
	AggregateID() string
	OccurredAt() time.Time
}

type OrderCompletedEvent struct {
	OrderID     string
	CustomerID  string
	TotalAmount int64
	CompletedAt time.Time
}

func (e *OrderCompletedEvent) EventType() string     { return "order.completed" }
func (e *OrderCompletedEvent) AggregateID() string   { return e.OrderID }
func (e *OrderCompletedEvent) OccurredAt() time.Time { return e.CompletedAt }
