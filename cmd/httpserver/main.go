package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/TobiasPartzsch/httpfromtcp/internal/headers"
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
	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin") {
		proxyHandler(w, req)
		return
	}

	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		_ = writeHTML(w, response.StatusCodeBadRequest)
	case "/myproblem":
		_ = writeHTML(w, response.StatusCodeInternalServerError)
	case "/video":
		videoHandler(w, req)
	default:
		_ = writeHTML(w, response.StatusCodeSuccess)
	}
}

func proxyHandler(w *response.Writer, req *request.Request) {
	target := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	url := "https://httpbin.org/" + target
	fmt.Println("Proxying to", url)
	resp, err := http.Get(url)
	if err != nil {
		_ = writeHTML(w, response.StatusCodeInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.WriteStatusLine(response.StatusCodeSuccess)
	h := response.GetDefaultHeaders(0)
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	h.Remove("Content-Length")
	w.WriteHeaders(h)

	fullBody := make([]byte, 0)

	const maxChunkSize = 1024
	buffer := make([]byte, maxChunkSize)
	for {
		n, err := resp.Body.Read(buffer)
		fmt.Println("Read", n, "bytes")
		if n > 0 {
			_, err = w.WriteChunkedBody(buffer[:n])
			if err != nil {
				fmt.Println("Error writing chunked body:", err)
				break
			}
			fullBody = append(fullBody, buffer[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error reading response body:", err)
			break
		}
	}
	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		fmt.Println("Error writing chunked body done:", err)
	}
	trailers := headers.NewHeaders()
	sha256 := fmt.Sprintf("%x", sha256.Sum256(fullBody))
	trailers.Set("X-Content-SHA256", sha256)
	trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))
	err = w.WriteTrailers(trailers)
	if err != nil {
		fmt.Println("Error writing trailers:", err)
	}
	fmt.Println("Wrote trailers")
}

func videoHandler(w *response.Writer, req *request.Request) {
	const filepath = "assets/vim.mp4"
	data, err := os.ReadFile(filepath)
	if err != nil {
		_ = writeHTML(w, response.StatusCodeInternalServerError)
		return
	}

	w.WriteStatusLine(response.StatusCodeSuccess)
	h := response.GetDefaultHeaders(len(data))
	h.Set("Content-Type", "video/mp4")
	w.WriteHeaders(h)

	_, err = w.WriteBody(data)
	if err != nil {
		fmt.Println("Error writing video:", err)
	}
	fmt.Println("Wrote video")
}
