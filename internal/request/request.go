package request

import (
	"bytes"
	"errors"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/requestline"
	"io"
)

const separator = "\r\n"

type State int

const simple_response = "HTTP/1.1 200 OK\r\nConnection: close\r\n\r\n"

const (
	Initialize         State = 0 // In this state we are parsing the request line
	RequestHeaderState State = 1 // In this state we are parsing the header
	RequestBodyState   State = 2
	Done               State = 3 // In this state we are done parsing whole of it
)

type Request struct {
	RequestLine requestline.RequestLine
	Header      headers.Headers
	Body        []byte
	State       State
}

var ErrIncompleteData = errors.New("Needs more data to be parse the request line.")
var ErrExceedBodyLength = errors.New("Body length exceeds.")
var ErrShortBodyLength = errors.New("Body length exceeds.")

func (r *Request) parse(data []byte) (n int, err error) {
	switch r.State {
	case Initialize:
		n, done, err := r.RequestLine.Parse(data)
		if err != nil {
			return n, err
		}
		if done {
			r.State = RequestHeaderState
		}

		return n, nil
	case RequestHeaderState:
		n, done, err := r.Header.Parse(data)

		if err != nil {
			return n, err
		}
		if done {
			r.State = RequestBodyState
		}

		return n, nil
	case RequestBodyState:
		contentLength, err := r.Header.GetContentLength()
		if err != nil {
			if err == headers.ErrHeaderDoNotExist {
				return 0, nil
			}
			return 0, err
		}

		if len(data) > contentLength {
			return 0, ErrExceedBodyLength
		}
		if len(data) == contentLength {
			r.Body = data
		}

		// no need to consume since we don't want the buffer to be erase.
		return 0, nil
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
			if request.State == RequestBodyState {
				// disregard error since we already parsed the header.
				contentLength, _ := request.Header.GetContentLength()
				if len(buffer) < contentLength && request.RequestLine.Method != "GET" {
					return request, ErrShortBodyLength
				}
			}
			return request, nil
		}

		readIndex += byteRead

		byteConsume, err := request.parse(buffer[:readIndex])

		if err != nil {
			if !(errors.Is(err, requestline.ErrIncompleteData) || errors.Is(err, headers.ErrIncompleteData)) {
				return request, err
			}
		}

		if request.State == Done {
			return request, err
		}

		if byteConsume > 0 {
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
