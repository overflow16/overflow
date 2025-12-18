# Go HTTP Load Testing Tool

A simple yet effective HTTP load testing tool written in Go. This tool allows you to send concurrent GET requests to a specified URL with configurable parameters.

## Features

- Concurrent HTTP GET requests
- Configurable number of requests and concurrency level
- Request timeout handling
- Detailed statistics and reporting
- Proper error handling

## Requirements

- Go 1.16 or higher

## Usage

### Running the tool

```bash
go run main.go -url TARGET_URL -concurrency CONCURRENCY -requests REQUESTS
```

### Options

- `-url` : Target URL for GET requests (required)
- `-concurrency` : Number of concurrent requests to send (default: 1)
- `-requests` : Total number of requests to send (default: 1)
- `-timeout` : Timeout for each request (default: 30s)
- `-help` : Show help message

### Example

```bash
# Send 100 requests with 10 concurrent connections
go run main.go -url https://example.com -concurrency 10 -requests 100

# Send 50 requests with 5 concurrent connections and 10 seconds timeout
go run main.go -url https://api.example.com/data -concurrency 5 -requests 50 -timeout 10s
```

## Output Statistics

The tool provides comprehensive statistics including:

- Target URL
- Concurrency level
- Total requests
- Duration
- Success rate
- Average, minimum, and maximum latencies
- Error count

## Building the binary

To build a standalone executable:

```bash
go build -o loadtester main.go
./loadtester -url https://example.com -concurrency 10 -requests 100
```

## Best Practices

This tool follows Go best practices such as:

- Proper error handling
- Resource management (using defer for cleanup)
- Efficient concurrency patterns (goroutines and channels)
- Clear and organized code structure
- Context-aware HTTP clients