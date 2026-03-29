# Building HTTP/1.1 From Scratch in Go

Companion code for the blog series on building an HTTP/1.1 server from raw TCP sockets.

## Series Overview

Most developers jump straight to `net/http` and start defining routes, which works fine until something breaks in a way the framework can't explain. This series starts at the bottom: raw bytes, TCP sockets, and the framing problem you have to solve before HTTP even makes sense.

## Blog Posts

1. **How Programs Talk to Each Other: Files, Pipes, & Sockets** - Understanding inter-process communication fundamentals

## What We're Building

A fully working HTTP/1.1 server that can:
- Serve HTML
- Handle JSON APIs
- Download files
- Process webhooks

## Running the Code

```bash
go run .
```

## License

MIT
