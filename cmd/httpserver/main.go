package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/TobiasPartzsch/httpfromtcp/internal/request"
	"github.com/TobiasPartzsch/httpfromtcp/internal/response"
	"github.com/TobiasPartzsch/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, handleRequest)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

var htmlByStatus = map[response.StatusCode][]byte{
	response.StatusCodeBadRequest: []byte(`<html>
<head><title>400 Bad Request</title></head>
<body><h1>Bad Request</h1><p>Your request honestly kinda sucked.</p></body>
</html>`),
	response.StatusCodeInternalServerError: []byte(`<html>
<head><title>500 Internal Server Error</title></head>
<body><h1>Internal Server Error</h1><p>Okay, you know what? This one is on me.</p></body>
</html>`),
	response.StatusCodeSuccess: []byte(`<html>
<head><title>200 OK</title></head>
<body><h1>Success!</h1><p>Your request was an absolute banger.</p></body>
</html>`),
}

func writeHTML(w *response.Writer, code response.StatusCode) error {
	body, ok := htmlByStatus[code]
	if !ok {
		body = []byte(`<html><body><h1>Unknown</h1></body></html>`)
	}
	if err := w.WriteStatusLine(code); err != nil {
		return err
	}
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	if err := w.WriteHeaders(h); err != nil {
		return err
	}
	_, err := w.WriteBody(body)
	return err
}

func handleRequest(w *response.Writer, req *request.Request) {
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		_ = writeHTML(w, response.StatusCodeBadRequest)
	case "/myproblem":
		_ = writeHTML(w, response.StatusCodeInternalServerError)
	default:
		_ = writeHTML(w, response.StatusCodeSuccess)
	}
}
