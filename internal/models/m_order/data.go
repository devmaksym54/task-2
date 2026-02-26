package m_order

import (
	"time"

	"cloud.google.com/go/spanner"
)

type Row struct {
	OrderID     string
	CustomerID  string
	TotalAmount int64
	Status      string
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt time.Time
}

func InsertMut(r *Row) *spanner.Mutation {
	return spanner.Insert(TableName, []string{
		OrderID, CustomerID, TotalAmount, Status, Version, CreatedAt, UpdatedAt, CompletedAt,
	}, []interface{}{
		r.OrderID, r.CustomerID, r.TotalAmount, r.Status, r.Version, r.CreatedAt, r.UpdatedAt, r.CompletedAt,
	})
}
