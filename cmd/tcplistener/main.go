package main

import (
	"fmt"
	"log"
	"net"

	"github.com/TobiasPartzsch/httpfromtcp/internal/request"
)

func handle(conn net.Conn) {
	r, err := request.RequestFromReader(conn)
	if err != nil {
		log.Fatalf("error parsing request: %s\n", err.Error())
	}
	outputFormat := `Request line:
- Method: %v
- Target: %v
- Version: %v`
	fmt.Printf(
		outputFormat,
		r.RequestLine.Method,
		r.RequestLine.RequestTarget,
		r.RequestLine.HttpVersion,
	)
}

func main() {
	ln, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("accept:", err)
			continue
		}
		go handle(conn)
	}
}
