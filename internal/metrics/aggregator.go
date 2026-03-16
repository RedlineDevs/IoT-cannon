package metrics

import (
	"fmt"
	"sort"
	"time"
)

type Shot struct {
	Code    int
	Latency time.Duration
}

type Aggregator struct {
	shots chan Shot
}

func NewAggregator(bufferSize int) *Aggregator {
	return &Aggregator{
		shots: make(chan Shot, bufferSize),
	}
}

func (a *Aggregator) Record() chan<- Shot {
	return a.shots
}

func (a *Aggregator) Run() {
	var totalRequests uint64
	var totalErrors uint64
	var latencies []time.Duration

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case s := <-a.shots:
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
