package headers

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Headers map[string]string

func validSpecialCharacter(char byte) bool {
	switch char {
	case '!':
	case '#':
	case '$':
	case '%':
	case '&':
	case '\'':
	case '*':
	case '+':
	case '-':
	case '.':
	case '^':
	case '_':
	case '`':
	case '|':
	case '~':
	default:
		return false
	}
	return true
}

var ErrNotValidHeaderName = errors.New("Not a valid field name")

func fixFieldName(fieldName []byte) (fixFiledName string, err error) {

	for i := 0; i < len(fieldName); i++ {
		if !((fieldName[i] >= 'A' && fieldName[i] <= 'Z') || (fieldName[i] >= 'a' && fieldName[i] <= 'z') || (fieldName[i] >= '0' && fieldName[i] <= '9') || validSpecialCharacter(fieldName[i])) {
			return "", ErrNotValidHeaderName
		}
	}
	return strings.ToLower(string(fieldName)), nil
}

var ErrHeaderDoNotExist = errors.New("Headers do not exist")

// Returns errors when name isn't A-Z, a-z,0-0,'!', '#', '$', '%', '&', ”', '*', '+', '-', '.', '^', '_', '`', '|', '~' .
// It also returns error when the header do not exist.
func (h Headers) Get(name string) (string, error) {
	name, err := fixFieldName([]byte(name))
	if err != nil {
		return "", err
	}
	val, ok := h[name]
	if !ok {
		return "", ErrHeaderDoNotExist
	}
	return val, nil
}

// Returns error when content-length isn't number, field name isn't parsable.
func (h Headers) GetContentLength() (int, error) {
	data, err := h.Get("content-length")
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(data)
}

func parseRawHeader(data []byte) (name string, value string, err error) {
	parts := bytes.SplitN(data, []byte(":"), 2)

	if len(parts) != 2 {
		return "", "", fmt.Errorf("Malformed header:%s", data)
	}

	if bytes.Contains(parts[0], []byte(" ")) {
		return "", "", fmt.Errorf("Field name should not consist of white spaces: %q", parts[0])
	}

	name, err = fixFieldName(parts[0])

	if err != nil {
		return "", "", fmt.Errorf("It should be a valid field name: %q", parts[0])
	}

	value = string(bytes.TrimSpace(parts[1]))

	return name, value, nil
}

var ErrIncompleteData = errors.New("Needs more data to be parse the request line.")

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	r := []byte("\r\n")
	var read int

	for {
		idx := bytes.Index(data[read:], r)

		if idx == -1 {
			return read, false, ErrIncompleteData
		}
		if idx == 0 {
			return read + 2, true, nil
		}
		name, value, err := parseRawHeader(data[read : read+idx])

		if err != nil {
			return 0, false, err
		}

		// Check if the headers exist already
		existingValue, ok := h[name]
		if ok {
			h[name] = fmt.Sprintf("%s,%s", existingValue, value)
		} else {
			h[name] = value
		}

		read += (idx + 2)
	}
}

func NewHeaders() Headers {
	return make(Headers)
}
