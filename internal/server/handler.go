package server

import (
	"github.com/TobiasPartzsch/httpfromtcp/internal/request"
	"github.com/TobiasPartzsch/httpfromtcp/internal/response"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

func (he HandlerError) Write(w response.Writer) {
	w.WriteStatusLine(he.StatusCode)
	messageBytes := []byte(he.Message)
	headers := response.GetDefaultHeaders(len(messageBytes))
	w.WriteHeaders(headers)
	w.WriteBody(messageBytes)
}
