package main

import (
	"flag"
	"fmt"
	"os"
	"time"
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
}