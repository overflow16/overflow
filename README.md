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
go run main.go -u TARGET_URL -c CONCURRENCY -n REQUESTS
```

### Options

- `-u` : Target URL for GET requests (required)
- `-c` : Number of concurrent requests to send (default: 1)
- `-n` : Total number of requests to send (default: 1)
- `-t` : Timeout for each request (default: 30s)
- `-h` : Show help message
- `-v` : Enable verbose output

### Example

```bash
# Send 100 requests with 10 concurrent connections
go run main.go -u https://example.com -c 10 -n 100

# Send 50 requests with 5 concurrent connections and 10 seconds timeout
go run main.go -u https://api.example.com/data -c 5 -n 50 -t 10s

# Send 100 requests with 10 concurrent connections and verbose output
go run main.go -u https://example.com -c 10 -n 100 -v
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
