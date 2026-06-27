package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"httpfromtcp/internal/headers"
	"io"
)

const separator = "\r\n"

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}
type State int

const simple_response = "HTTP/1.1 200 OK\r\nConnection: close\r\n\r\n"

const (
	Initialize         State = 0 // In this state we are parsing the request line
	RequestHeaderState State = 1 // In this state we are parsing the header
	Done               State = 2 // In this state we are done parsing whole of it
)

type Request struct {
	RequestLine RequestLine
	Header      headers.Headers
	Body        []byte
	State       State
}

var ErrIncompleteData = errors.New("Needs more data to be parse the request line.")
var ErrUnsupportedHttpMethod = errors.New("Unsupported HTTP method")

func (r *Request) parse(data []byte) (n int, err error) {
	switch r.State {
	case Initialize:
		byteConsume, err := parseRequestLine(data)
		if err != nil {
			return byteConsume, ErrIncompleteData
		}

		requestLine := data[:byteConsume]
		parts := bytes.Split(requestLine, []byte(" "))
		if len(parts) != 3 {
			// TODO: return error not a valid requestline
		}
		method := parts[0]
		if !(bytes.Equal(method, []byte("GET")) || bytes.Equal(method, []byte("POST")) || bytes.Equal(method, []byte("PUT")) || bytes.Equal(method, []byte("DELETE"))) {
			return 0, ErrUnsupportedHttpMethod
		}
		request_target := parts[1]
		http_version := bytes.Split(parts[2], []byte("/"))[1]
		r.RequestLine = RequestLine{HttpVersion: string(http_version), RequestTarget: string(request_target), Method: string(method)}
		r.State = RequestHeaderState
		return byteConsume + 2, nil
	case RequestHeaderState:
		n, done, err := r.Header.Parse(data)

		if err != nil {
			return n, err
		}
		if done {
			return n, nil
		}

		return n, nil
	default:
		return 0, nil
	}

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buffer := make([]byte, 8)
	request := &Request{}
	request.Header = headers.NewHeaders()

	var readIndex int

	for {
		if readIndex == len(buffer) {
			resize := make([]byte, len(buffer)+8)
			copy(resize, buffer)
			buffer = resize
		}

		byteRead, readErr := reader.Read(buffer[readIndex:])

		if readErr != nil {
			if readErr == io.EOF {
				return request, nil
			}
		}

		readIndex += byteRead

		byteConsume, err := request.parse(buffer[:readIndex])

		if err != nil {
			if errors.Is(err, ErrUnsupportedHttpMethod) {
				return request, err
			}

		}
		if byteConsume > 0 {
			j, _ := json.MarshalIndent(request.Header, "", " ")
			fmt.Println(string(j), byteConsume)
			succedingByteLength := readIndex - byteConsume
			removeUnused := make([]byte, succedingByteLength)
			copy(removeUnused, buffer[byteConsume:readIndex])
			buffer = removeUnused
			readIndex = succedingByteLength
		}
	}
}

func parseRequestLine(data []byte) (byteConsume int, err error) {
	index := bytes.Index(data, []byte("\r\n"))
	if index == -1 {
		return 0, errors.New("Needs more data to be parsed.")
	}
	return index, nil
}
