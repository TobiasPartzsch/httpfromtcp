package headers

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

const crlf = "\r\n"

type Headers map[string]string

func NewHeaders() Headers {
	return map[string]string{}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		// the empty line
		// headers are done, consume the CRLF
		return 2, true, nil
	}

	parts := bytes.SplitN(data[:idx], []byte(":"), 2)
	key := strings.ToLower(string(parts[0]))
	value := bytes.TrimSpace(parts[1])

	if !isKeyValid(key) {
		return 0, false, fmt.Errorf("invalid header token found: %s", key)
	}
	oldValue, exists := h[key]
	var newValue string
	if exists {
		newValue = oldValue + ", " + string(value)
	} else {
		newValue = string(value)
	}

	h.Set(key, newValue)
	return idx + 2, false, nil
}

func (h Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	v, ok := h[key]
	return v, ok
}

func (h Headers) Set(key, value string) {
	h[key] = value
}

func (h Headers) Remove(key string) {
	key = strings.ToLower(key)
	delete(h, key)
}

var tokenChars = []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}

func isKeyValid(key string) bool {
	if len(key) == 0 {
		return false
	}
	for _, c := range key {
		if c >= 'a' && c <= 'z' {
			continue
		}
		if c >= '0' && c <= '9' {
			continue
		}
		if slices.Contains(tokenChars, c) {
			continue
		}
		return false
	}
	return true
}
