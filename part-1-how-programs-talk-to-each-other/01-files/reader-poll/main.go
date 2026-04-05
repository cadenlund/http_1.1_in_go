package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

var POLL_INTERVAL = 2 * time.Second

func main() {
	// Create the tmp directory and file if they don't exist
	os.MkdirAll("../tmp", 0755)
	fd, err := os.OpenFile("../tmp/data.txt", os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}

	// Preallocate a buffer slice
	buf := make([]byte, 4096)

	// Loop indefinitely and check for EOF
	for {
		n, err := fd.Read(buf)
		if n > 0 {
			fmt.Printf("Data found:\n\n%s\n", buf[:n]) // up to n, not rest of buf
		}
		if err == io.EOF {
			time.Sleep(POLL_INTERVAL)
			continue
		}
		// Any other error is fatal
		if err != nil {
			log.Fatalf("Failed to read from file: %v", err)
		}
	}
}
