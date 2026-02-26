package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestOrderCompletedEvent_interface(t *testing.T) {
	at := time.Now()
	e := &OrderCompletedEvent{
		OrderID:     "ord1",
		CustomerID:  "cust1",
		TotalAmount: 1000,
		CompletedAt: at,
	}
	assert.Equal(t, "order.completed", e.EventType())
	assert.Equal(t, "ord1", e.AggregateID())
	assert.True(t, e.OccurredAt().Equal(at))
}
