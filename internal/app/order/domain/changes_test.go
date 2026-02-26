package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewChangeTracker(t *testing.T) {
	c := NewChangeTracker()
	assert.NotNil(t, c)
	assert.False(t, c.Dirty(FieldStatus))
	assert.False(t, c.Dirty(FieldUpdatedAt))
}

func TestChangeTracker_MarkDirty_and_Dirty(t *testing.T) {
	c := NewChangeTracker()
	c.MarkDirty(FieldStatus)
	assert.True(t, c.Dirty(FieldStatus))
	assert.False(t, c.Dirty(FieldUpdatedAt))
	c.MarkDirty(FieldUpdatedAt)
	assert.True(t, c.Dirty(FieldUpdatedAt))
}

func TestChangeTracker_MarkDirty_nilReceiver(t *testing.T) {
	var c *ChangeTracker
	assert.NotPanics(t, func() { c.MarkDirty(FieldStatus) })
	assert.False(t, c.Dirty(FieldStatus))
}
