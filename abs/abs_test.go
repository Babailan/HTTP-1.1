package abs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlagParser(t *testing.T) {
	assert := assert.New(t)
	assert.Equal("[s]", "[s]")
	assert.Equal("s", "[s]]")
	assert.Equal("[s", "[[s]")
}
