package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/RedlineDevs/iot-cannon/internal/metrics"
	"github.com/RedlineDevs/iot-cannon/internal/network"
	"github.com/RedlineDevs/iot-cannon/internal/simulation"
)

func main() {
	target := flag.String("target", "", "Target URL to shoot at")
	devices := flag.Int("devices", 10, "Number of concurrent IoT devices")
	rate := flag.Duration("rate", time.Second, "Reporting rate per device")
	debug := flag.Bool("debug", false, "Enable debug logging (prints first 5 response bodies)")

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

	client := network.NewClient(*devices)

	aggregator := metrics.NewAggregator(*devices * 2)
	go aggregator.Run()
	shots := aggregator.Record()

	payloadGen := &simulation.JSONPayloadGenerator{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var debugCount atomic.Uint32

	for i := 0; i < *devices; i++ {
		go func(id int) {
			dev := simulation.NewDevice(id)
			dev.InitialJitter()

			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				dev.Step()

				data, err := payloadGen.Generate(dev)
				if err != nil {
					time.Sleep(*rate)
					continue
				}

				reqCtx, reqCancel := context.WithTimeout(ctx, 10*time.Second)
				req, err := http.NewRequestWithContext(reqCtx, "POST", *target, bytes.NewBuffer(data))
				if err != nil {
					reqCancel()
					time.Sleep(*rate)
					continue
				}
				req.Header.Set("Content-Type", "application/json")

				start := time.Now()
				resp, err := client.Do(req)
				elapsed := time.Since(start)
				reqCancel()

				code := 500
				if err == nil {
					code = resp.StatusCode
					if *debug && debugCount.Add(1) <= 5 {
						bodyBytes, _ := io.ReadAll(resp.Body)
						fmt.Printf("DEBUG [dev-%d]: Response Body: %s\n", id, string(bodyBytes))
					} else {
						io.Copy(io.Discard, resp.Body)
					}
					resp.Body.Close()
				}

				shot := metrics.Shot{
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

	// Setup graceful shutdown signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigChan:
		fmt.Println("\nReceived interrupt signal. Shutting down cannon...")
		cancel() // Signal all goroutines to stop
		
		// Stop the aggregator from printing dynamically
		aggregator.Stop()
		
		// Wait a moment for final metrics to flush to the channel (Gotta let the last batch finish)
		time.Sleep(500 * time.Millisecond)
		
		fmt.Printf("\n--- IoT Cannon Run Summary ---\n")
		fmt.Printf("Total Requests Sent: %d\n", aggregator.TotalRequests())
		fmt.Printf("Total Errors:        %d\n", aggregator.TotalErrors())
		fmt.Printf("Final Error Rate:    %.2f%%\n", aggregator.ErrorRate())
		fmt.Printf("Overall P99 Latency: %s\n", aggregator.P99())
		os.Exit(0)
	}
}