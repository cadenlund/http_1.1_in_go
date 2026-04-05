package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	// We create the tmp directory since OpenFile does not create directories.
	// We give owners read, write, & execute permissions while giving group/public read
	// & execute permissions. Execute allows people to enter the file.
	os.MkdirAll("../tmp", 0755)

	// We combine write only, create if not exists, & truncate to 0 on open flags
	// Owner can read and write, group can read, everyone else can read
	fd, err := os.OpenFile("../tmp/data.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err) // Log + exit
	}

	// Close file at end of main
	defer fd.Close()

	// Write to the file descriptor message + Process id
	fmt.Fprintf(fd, "Hello from writer with PID: %d\n", os.Getpid())
}
