package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

var SLEEP_TIME = 2 * time.Second

func main() {
	// First create a pipe, returns read/write file descriptors
	r, w, err := os.Pipe()
	if err != nil {
		log.Fatalf("Failed to create pipe: %v", err)
	}

	// writer goroutine, closes write end when done so io.ReadAll unblocks
	go func() {
		time.Sleep(SLEEP_TIME)
		fmt.Fprintf(w, "Hello from process id: %d", os.Getpid())
		w.Close()
	}()

	// io.readall blocks here until a write hits the pipe
	data, err := io.ReadAll(r)
	if err != nil {
		log.Fatalf("Failed to read from pipe: %v", err)
	}

	fmt.Printf("Reader received:\n\n%s\n", data)
}
