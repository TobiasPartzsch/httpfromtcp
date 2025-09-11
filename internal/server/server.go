package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/TobiasPartzsch/httpfromtcp/internal/request"
	"github.com/TobiasPartzsch/httpfromtcp/internal/response"
)

// Server is an HTTP 1.1 server
type Server struct {
	handler  Handler
	listener net.Listener
	closed   atomic.Bool
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	s := &Server{
		listener: listener,
		handler:  handler,
	}
	go s.listen()
	return s, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	w := response.NewWriter(conn)
	req, err := request.RequestFromReader(conn)
	if err != nil {
		w.WriteStatusLine(response.StatusCodeBadRequest)
		body := fmt.Appendf(nil, "<html>Error parsing request: %v</html>", err)
		// w.WriteHeaders(response.GetDefaultHeaders(len(body)))
		// w.WriteBody(body)
		h := response.GetDefaultHeaders(len(body))
		h.Set("Content-Type", "text/html")
		w.WriteHeaders(h)
		w.WriteBody(body)
		return
	}
	s.handler(w, req)
}
