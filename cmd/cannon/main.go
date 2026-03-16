package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"time"
)

type Device struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
}

type Shot struct {
	Code    int
	Latency time.Duration
}

func main() {
	target := flag.String("target", "", "Target URL to shoot at")
	devices := flag.Int("devices", 10, "Number of concurrent IoT devices")
	rate := flag.Duration("rate", time.Second, "Reporting rate per device")

	flag.Parse()

	if *target == "" {
		fmt.Fprintln(os.Stderr, "Error: target URL is required")
		os.Exit(1)
	}

	if *devices <= 0 {
		fmt.Fprintln(os.Stderr, "Error: devices must be greater than 0")
		os.Exit(1)
	}

	fmt.Printf("Cannon Configuration:\n")
	fmt.Printf("  Target:  %s\n", *target)
	fmt.Printf("  Devices: %d\n", *devices)
	fmt.Printf("  Rate:    %s\n", *rate)

	transport := &http.Transport{
		MaxIdleConns:        *devices,
		MaxIdleConnsPerHost: *devices,
		IdleConnTimeout:     90 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	shots := make(chan Shot, *devices*2)

	for i := 0; i < *devices; i++ {
		go func(id int) {
			source := rand.NewSource(time.Now().UnixNano() + int64(id))
			rng := rand.New(source)

			dev := Device{
				ID: fmt.Sprintf("dev-%d", id),
				X:  rng.Intn(1000),
				Y:  rng.Intn(1000),
			}

			time.Sleep(time.Duration(rng.Intn(1000)) * time.Millisecond)

			for {
				dev.X += rng.Intn(11) - 5
				dev.Y += rng.Intn(11) - 5

				data, err := json.Marshal(dev)
				if err != nil {
					time.Sleep(*rate)
					continue
				}

				req, err := http.NewRequest("POST", *target, bytes.NewBuffer(data))
				if err != nil {
					time.Sleep(*rate)
					continue
				}
				req.Header.Set("Content-Type", "application/json")

				start := time.Now()
				resp, err := client.Do(req)
				elapsed := time.Since(start)

				code := 500
				if err == nil {
					code = resp.StatusCode
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}

				shot := Shot{
					Code:    code,
					Latency: elapsed,
				}

				select {
				case shots <- shot:
				default:
				}

				time.Sleep(*rate)
			}
		}(i)
	}

	var totalRequests uint64
	var totalErrors uint64
	var latencies []time.Duration

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case s := <-shots:
			totalRequests++
			if s.Code >= 400 {
				totalErrors++
			}
			latencies = append(latencies, s.Latency)

		case <-ticker.C:
			fmt.Print("\033[H\033[2J")

			var p99 time.Duration
			if len(latencies) > 0 {
				sort.Slice(latencies, func(i, j int) bool {
					return latencies[i] < latencies[j]
				})
				
				idx := int(float64(len(latencies)) * 0.99)
				p99 = latencies[idx]
			}

			errorRate := 0.0
			if totalRequests > 0 {
				errorRate = (float64(totalErrors) / float64(totalRequests)) * 100
			}

			fmt.Printf("--- IoT Cannon Terminal ---\n")
			fmt.Printf("Total Requests: %d\n", totalRequests)
			fmt.Printf("Error Rate:     %.2f%%\n", errorRate)
			fmt.Printf("P99 Latency:    %s\n", p99)
			fmt.Printf("Window Size:    %d\n", len(latencies))

			latencies = latencies[:0]
		}
	}
}