package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

// RequestResult holds the result of a single HTTP request
type RequestResult struct {
	Status int
	Latency time.Duration
	Error   error
}

func main() {
	var (
		url        = flag.String("u", "", "Target URL for GET requests")
		concurrency = flag.Int("c", 1, "Number of concurrent requests")
		requests    = flag.Int("n", 1, "Total number of requests to send")
		timeout     = flag.Duration("t", 30*time.Second, "Timeout for each request")
		help       = flag.Bool("h", false, "Show help message")
		verbose    = flag.Bool("v", false, "Enable verbose output")
	)

	flag.Parse()

	if *help || *url == "" || *concurrency <= 0 || *requests <= 0 {
		printUsage()
		return
	}

	if *concurrency > *requests {
		log.Printf("Warning: concurrency (%d) is greater than total requests (%d). Setting concurrency to %d.",
			*concurrency, *requests, *requests)
		*concurrency = *requests
	}

	client := &http.Client{
		Timeout: *timeout,
	}

	results := make(chan RequestResult, *concurrency)
	var wg sync.WaitGroup

	// Create worker pool
	tokens := make(chan struct{}, *concurrency)
	for i := 0; i < *concurrency; i++ {
		tokens <- struct{}{}
	}

	// Start workers
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range tokens {
				result := makeRequest(*client, *url)
				results <- result

				// Release token back to pool
				if len(results) < cap(results) {
					select {
					case tokens <- struct{}{}:
					default:
						// Channel is full, don't block
					}
				}
			}
		}()
	}

	// Send requests
	startTime := time.Now()
	go func() {
		defer close(results)
		for i := 0; i < *requests; i++ {
			// Acquire token
			<-tokens

			// Release token after processing completes
			go func() {
				time.Sleep(time.Nanosecond) // Small delay to allow scheduling
				if len(results) < cap(results) {
					select {
					case tokens <- struct{}{}:
					default:
					}
				}
			}()
		}

		// Close results channel after all requests are done
		wg.Wait()
	}()

	// Collect results
	var successCount, errorCount int
	var totalLatency time.Duration
	var minLatency, maxLatency time.Duration

	for i := 0; i < *requests; i++ {
		result := <-results

		if result.Error != nil {
			errorCount++
			if *verbose {
				log.Printf("Request failed: %v", result.Error)
			}
		} else {
			successCount++
			totalLatency += result.Latency
			if minLatency == 0 || result.Latency < minLatency {
				minLatency = result.Latency
			}
			if result.Latency > maxLatency {
				maxLatency = result.Latency
			}

			if *verbose {
				log.Printf("Request succeeded with status %d, latency %v", result.Status, result.Latency)
			}
		}
	}

	duration := time.Since(startTime)

	// Print statistics
	fmt.Printf("\nLoad Test Results:\n")
	fmt.Printf("==================\n")
	fmt.Printf("Target URL: %s\n", *url)
	fmt.Printf("Concurrency: %d\n", *concurrency)
	fmt.Printf("Total Requests: %d\n", *requests)
	fmt.Printf("Duration: %v\n", duration)
	fmt.Printf("Success Rate: %.2f%% (%d/%d)\n",
		float64(successCount)/float64(*requests)*100, successCount, *requests)

	if successCount > 0 {
		avgLatency := totalLatency / time.Duration(successCount)
		fmt.Printf("Average Latency: %v\n", avgLatency)
		fmt.Printf("Min Latency: %v\n", minLatency)
		fmt.Printf("Max Latency: %v\n", maxLatency)
	}

	if errorCount > 0 {
		fmt.Printf("Errors: %d\n", errorCount)
	}
}

// makeRequest sends a single GET request and measures latency
func makeRequest(client http.Client, url string) RequestResult {
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		return RequestResult{Error: err}
	}
	defer resp.Body.Close()

	// Read response body to ensure full request completion
	_, err = io.ReadAll(resp.Body)
	if err != nil {
		return RequestResult{Error: err}
	}

	latency := time.Since(start)

	return RequestResult{
		Status:  resp.StatusCode,
		Latency: latency,
		Error:   nil,
	}
}

// printUsage prints the command line usage
func printUsage() {
	fmt.Println("Usage: go run main.go [options]")
	fmt.Println("Options:")
	flag.PrintDefaults()
	fmt.Println("\nExample: go run main.go -u https://example.com -c 10 -n 100")
}