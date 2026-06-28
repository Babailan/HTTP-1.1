package requestline

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLine(t *testing.T) {
	t.Run("Standard Request-Line", func(t *testing.T) {
		requestLine := NewRequestLine()
		byteConsume, done, err := requestLine.Parse([]byte("GET /coffee HTTP/1.1\r\nContent-Type: text/plain\r\n\r\n"))
		require.NoError(t, err)
		assert.Equal(t, 22, byteConsume)
		assert.True(t, done)
	})
	t.Run("Malformed RequestLine", func(t *testing.T) {
		requestLine := NewRequestLine()
		_, _, err := requestLine.Parse([]byte("GET /coffee HTTP/1.1 dawijdaw\r\nContent-Type: text/plain\r\n\r\n"))
		require.ErrorIs(t, err, ErrMalformedRequestLine)
	})
	t.Run("Incomplete Data", func(t *testing.T) {
		requestLine := NewRequestLine()
		_, _, err := requestLine.Parse([]byte("GET /coffee "))
		require.ErrorIs(t, err, ErrIncompleteData)
	})
}
