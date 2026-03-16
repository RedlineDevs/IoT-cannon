package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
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

	for i := 0; i < *devices; i++ {
		go func(id int) {
			dev := Device{
				ID: fmt.Sprintf("dev-%d", id),
				X:  rand.Intn(1000),
				Y:  rand.Intn(1000),
			}

			time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)

			for {
				dev.X += rand.Intn(11) - 5
				dev.Y += rand.Intn(11) - 5

				data, _ := json.Marshal(dev)
				fmt.Println(string(data))

				time.Sleep(*rate)
			}
		}(i)
	}

	select {}
}