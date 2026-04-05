package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	// Socket, bind, listen - all in one call.
	ln, err := net.Listen("tcp", ":8000")
	if err != nil {
		log.Fatalf("Failed to create socket: %v", err)
	}

	// Loop through, accept connections, handle them concurrently.
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatalf("Failed to accept connection: %v", err)
		}

		go handle(conn)
	}
}

func handle(conn net.Conn) {
	// Close connection when done
	defer conn.Close()

	// Note that io.ReadAll waits until EOF which is only sent after client closes connection
	data, err := io.ReadAll(conn)
	if err != nil {
		log.Fatalf("Failed to read message from client: %v", err)
	}
	fmt.Printf("Data received:\n\n%s\n", string(data))

}
