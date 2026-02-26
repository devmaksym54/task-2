package commitplan

import (
	"testing"

	"cloud.google.com/go/spanner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPlan(t *testing.T) {
	p := NewPlan()
	assert.NotNil(t, p)
	muts := p.Mutations()
	assert.Empty(t, muts)
}

func TestPlan_Add(t *testing.T) {
	m := spanner.InsertMap("t", map[string]interface{}{"id": "x"})
	p := NewPlan()
	p.Add(m)
	muts := p.Mutations()
	assert.Len(t, muts, 1)
	p.Add(spanner.InsertMap("t", map[string]interface{}{"id": "y"}))
	muts = p.Mutations()
	assert.Len(t, muts, 2)
}

func TestPlan_Add_nil(t *testing.T) {
	p := NewPlan()
	p.Add(spanner.InsertMap("t", map[string]interface{}{"id": "x"}))
	p.Add(nil)
	muts := p.Mutations()
	assert.Len(t, muts, 1)
}

func TestPlan_AddConditionalUpdate(t *testing.T) {
	p := NewPlan()
	stmt := "UPDATE orders SET status = @status WHERE order_id = @order_id"
	params := map[string]interface{}{"status": "completed", "order_id": "ord1"}
	p.AddConditionalUpdate(stmt, params)
	cus := p.ConditionalUpdates()
	require.Len(t, cus, 1)
	assert.Equal(t, stmt, cus[0].Stmt)
	assert.Equal(t, params, cus[0].Params)
}

func TestPlan_AddConditionalUpdate_emptyStmt(t *testing.T) {
	p := NewPlan()
	p.AddConditionalUpdate("", map[string]interface{}{"x": 1})
	assert.Len(t, p.ConditionalUpdates(), 0)
}
