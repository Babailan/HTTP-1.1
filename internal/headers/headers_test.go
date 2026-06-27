package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaders(t *testing.T) {
	// 1. "Valid single header"
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		host, err := headers.Get("Host")
		assert.Nil(t, err)
		assert.Equal(t, "localhost:42069", host)
		assert.Equal(t, 23, n)
		assert.True(t, done)
	})

	// 2. "Valid single header with extra whitespace"
	t.Run("Valid single header with extra whitespace", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:           localhost:42069    \r\n\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		host, err := headers.Get("Host")
		assert.Nil(t, err)
		assert.Equal(t, "localhost:42069", host)
		assert.True(t, done)
		assert.Equal(t, 37, n)
	})

	// 3. "Valid 2 headers with existing headers"
	// This simulates the function being called over and over down the stream
	t.Run("Valid 2 headers with existing headers", func(t *testing.T) {
		headers := NewHeaders()
		headers["Sample-Header"] = "Sample-Header-Value"
		data := []byte("Host: localhost:42069\r\nUser-Agent: Go\r\n\r\n")

		n1, done1, err1 := headers.Parse(data)
		require.NoError(t, err1)
		host, err := headers.Get("Host")
		assert.Nil(t, err)
		assert.Equal(t, "localhost:42069", host)
		userAgent, err := headers.Get("User-Agent")
		assert.Nil(t, err)
		assert.Equal(t, "Go", userAgent)
		assert.Equal(t, "Sample-Header-Value", headers["Sample-Header"])
		assert.Equal(t, 39, n1)
		assert.True(t, done1)
	})

	// 4. "Valid done"
	// This tests what happens when the parser hits the final standalone CRLF
	t.Run("Valid done", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		assert.Equal(t, 0, n) // Consumes the 2 bytes of \r\n
		assert.True(t, done)  // Signal that header parsing is finished
	})

	// 5. "Invalid spacing header"
	t.Run("Invalid spacing header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("       Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)

		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})

	// 6. "Valid single header with body"
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\njdawoijdawoidjiawo")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		host, err := headers.Get("Host")
		assert.Nil(t, err)
		assert.Equal(t, "localhost:42069", host)
		assert.Equal(t, 23, n)
		assert.True(t, done)
	})
	// 7. "Invalid header with unsupported field-name character"
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Hàst: localhost:42069\r\n\r\n")
		_, _, err := headers.Parse(data)

		require.Error(t, err)
	})
	// 8. "Get Method even incase sensitive"
	t.Run("Get Method even incase sensitive", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		assert.Equal(t, 23, n)
		host, err := headers.Get("HoST")
		assert.Equal(t, "localhost:42069", host)
		assert.True(t, done)
	})
	// 9. "Multiple same headers"
	t.Run("Multiple same headers", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\nHOST: localhost:3000\r\n\r\n")
		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		host, err := headers.Get("Host")
		assert.Equal(t, "localhost:42069,localhost:3000", host)
		assert.True(t, done)
		assert.Equal(t, 45, n)
	})

}
