package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
	"github.com/RedlineDevs/iot-cannon/internal/metrics"
	"github.com/RedlineDevs/iot-cannon/internal/simulation"
)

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

	aggregator := metrics.NewAggregator(*devices * 2)
	go aggregator.Run()
	shots := aggregator.Record()

	payloadGen := &simulation.JSONPayloadGenerator{}

	for i := 0; i < *devices; i++ {
		go func(id int) {
			dev := simulation.NewDevice(id)
			dev.InitialJitter()

			for {
				dev.Step()

				data, err := payloadGen.Generate(dev)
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

	select {}
}