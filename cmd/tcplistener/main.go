package main

import (
	"fmt"
	"log"
	"net"

	"github.com/TobiasPartzsch/httpfromtcp/internal/lineio"
)

func handle(conn net.Conn) {
	lines := lineio.GetLinesChannel(conn)
	for line := range lines {
		fmt.Println("read:", line)
	}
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
