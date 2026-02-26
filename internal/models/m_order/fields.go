package m_order

const (
	OrderID      = "order_id"
	CustomerID   = "customer_id"
	TotalAmount  = "total_amount"
	Status       = "status"
	Version      = "version"
	CreatedAt    = "created_at"
	UpdatedAt    = "updated_at"
	CompletedAt  = "completed_at"
)

const TableName = "orders"

func Columns() []string {
	return []string{
		OrderID, CustomerID, TotalAmount, Status, Version, CreatedAt, UpdatedAt, CompletedAt,
	}
}
