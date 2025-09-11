package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/TobiasPartzsch/httpfromtcp/internal/headers"
)

type Request struct {
	RequestLine    RequestLine
	Headers        headers.Headers
	Body           []byte
	state          requestState
	bodyLengthRead int
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type requestState int

const (
	requestStateInitialized requestState = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

const crlf = "\r\n"
const bufferSize = 8

// growingBuffer encapsulates a growable byte buffer with cheap prefix consumption.
type growingBuffer struct {
	b []byte
	n int // bytes of valid data in b
}

func newGrowingBuffer(size int) *growingBuffer { return &growingBuffer{b: make([]byte, size)} }
func (g *growingBuffer) readSlice() []byte     { return g.b[:g.n] }
func (g *growingBuffer) writableBytes() int    { return len(g.b) - g.n }

// ensureFreeBytes at least k free bytes are available for writing
func (g *growingBuffer) ensureFreeBytes(k int) {
	if g.writableBytes() >= k {
		return
	}
	nb := make([]byte, max(len(g.b)*2, g.n+k))
	copy(nb, g.b[:g.n])
	g.b = nb
}

// consumeFirstBytes removes the first n bytes from the valid prefix
func (g *growingBuffer) consumeFirstBytes(n int) {
	if n <= 0 {
		return
	}
	if n >= g.n {
		g.n = 0
		return
	}
	copy(g.b, g.b[n:g.n])
	g.n -= n
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req := &Request{
		state:   requestStateInitialized,
		Headers: headers.NewHeaders(),
		Body:    make([]byte, 0),
	}
	gb := newGrowingBuffer(bufferSize)

	for req.state != requestStateDone {
		// Try parse what we have
		consumed, err := req.parse(gb.readSlice())
		if err != nil {
			return nil, err
		}
		if consumed > 0 {
			gb.consumeFirstBytes(consumed)
			continue
		}

		// Need more data
		gb.ensureFreeBytes(bufferSize)
		n, err := reader.Read(gb.b[gb.n:])
		if n > 0 {
			gb.n += n
		}
		if errors.Is(err, io.EOF) {
			// final parse attempt with remaining bytes
			consumed, perr := req.parse(gb.readSlice())
			if perr != nil {
				return nil, perr
			}
			if consumed > 0 {
				gb.consumeFirstBytes(consumed)
			}
			if req.state != requestStateDone {
				return nil, fmt.Errorf("unexpected EOF while parsing request")
			}
			break
		}
		if err != nil {
			return nil, err
		}
	}

	return req, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	idx := bytes.Index(data, []byte(crlf))
	if idx == -1 {
		return nil, 0, nil
	}
	requestLineText := string(data[:idx])
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return nil, 0, err
	}
	// include the CRLF in consumed count
	return requestLine, idx + len(crlf), nil
}

func requestLineFromString(str string) (*RequestLine, error) {
	parts := strings.Split(str, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("poorly formatted request-line: %s", str)
	}

	method := parts[0]
	if method == "" || method != strings.ToUpper(method) {
		return nil, fmt.Errorf("method must be uppercase")
	}
	for _, r := range method {
		if r < 'A' || r > 'Z' {
			return nil, fmt.Errorf("method must contain only A-Z")
		}
	}

	requestTarget := parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("malformed start-line: %s", str)
	}

	httpPart := versionParts[0]
	if httpPart != "HTTP" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", httpPart)
	}
	version := versionParts[1]
	if version != "1.1" {
		return nil, fmt.Errorf("unrecognized HTTP-version: %s", version)
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: requestTarget,
		HttpVersion:   version,
	}, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != requestStateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		totalBytesParsed += n
		if n == 0 {
			break
		}
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case requestStateInitialized:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.RequestLine = *requestLine
		r.state = requestStateParsingHeaders
		return n, nil
	case requestStateParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.state = requestStateParsingBody
		}
		return n, nil
	case requestStateParsingBody:
		contentLenStr, ok := r.Headers.Get("Content-Length")
		if !ok {
			// assume that if no content-length header is present, there is no body
			r.state = requestStateDone
			return len(data), nil
		}
		contentLen, err := strconv.Atoi(contentLenStr)
		if err != nil {
			return 0, fmt.Errorf("malformed Content-Length: %s", err)
		}
		r.Body = append(r.Body, data...)
		r.bodyLengthRead += len(data)
		if r.bodyLengthRead > contentLen {
			return 0, fmt.Errorf("Content-Length too large")
		}
		if r.bodyLengthRead == contentLen {
			r.state = requestStateDone
		}
		return len(data), nil
	case requestStateDone:
		return 0, fmt.Errorf("error: trying to read data in a done state")
	default:
		return 0, fmt.Errorf("unknown state")
	}
}
