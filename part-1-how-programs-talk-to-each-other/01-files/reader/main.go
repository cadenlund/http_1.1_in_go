package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	// Note: we can also use os.Open shorthand or os.ReadFile to not
	// have to deal with a file descriptor. ReadFile just returns a
	// slice of bytes instead of fd. 444 is read permissions for all
	fd, err := os.OpenFile("../tmp/data.txt", os.O_RDONLY, 0444)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}

	// ReadAll method repeatedly calls read syscall until
	// EOF and returns a byte slice.
	data, err := io.ReadAll(fd)
	if err != nil {
		log.Fatalf("Failed to read file contents: %v", err)
	}

	// Must cast to string or it will print in raw bytes
	fmt.Printf("Reader PID: %d\nData read in file:\n\n%v\n", os.Getpid(), string(data))
}
