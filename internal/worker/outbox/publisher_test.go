package outbox

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPublisher_defaults(t *testing.T) {
	p := NewPublisher(nil, nil, "topic", 0, 0)
	assert.NotNil(t, p)
}
