package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type Device struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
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
					log.Printf("Failed to marshal device state: %v", err)
					time.Sleep(*rate)
					continue
				}

				req, err := http.NewRequest("POST", *target, bytes.NewBuffer(data))
				if err != nil {
					log.Printf("Failed to create request: %v", err)
					time.Sleep(*rate)
					continue
				}
				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					log.Printf("Request failed: %v", err)
				} else {
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
				}

				time.Sleep(*rate)
			}
		}(i)
	}

	select {}
}