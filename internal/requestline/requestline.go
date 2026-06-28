package requestline

import (
	"bytes"
	"errors"
	"fmt"
)

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

var ErrIncompleteData = errors.New("Needs more data to be parsed.")
var ErrUnsupportedHttpMethod = errors.New("Unsupported HTTP method")
var ErrMalformedRequestLine = errors.New("Malformed request line")

func (rl *RequestLine) Parse(data []byte) (int, bool, error) {
	index := bytes.Index(data, []byte("\r\n"))
	if index == -1 {
		return 0, false, ErrIncompleteData
	}

	requestLine := data[:index]

	parts := bytes.Split(requestLine, []byte(" "))
	if len(parts) != 3 {
		// TODO: return error not a valid requestline
		fmt.Println(string(data))
		return index, false, ErrMalformedRequestLine
	}
	method := parts[0]
	if !(bytes.Equal(method, []byte("GET")) || bytes.Equal(method, []byte("POST")) || bytes.Equal(method, []byte("PUT")) || bytes.Equal(method, []byte("DELETE"))) {
		return index, false, ErrUnsupportedHttpMethod
	}
	request_target := parts[1]
	http_version := bytes.Split(parts[2], []byte("/"))[1]
	rl.Method = string(method)
	rl.RequestTarget = string(request_target)
	rl.HttpVersion = string(http_version)

	return index + 2, true, nil
}

func NewRequestLine() RequestLine {
	return RequestLine{}
}
