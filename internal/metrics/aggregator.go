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
	shots   chan Shot
	stop    chan struct{}
	
	// Metrics state
	totalReqs   uint64
	totalErrs   uint64
	latencies   []time.Duration
	lastP99     time.Duration
	lastErrRate float64
}

func NewAggregator(bufferSize int) *Aggregator {
	return &Aggregator{
		shots: make(chan Shot, bufferSize),
		stop:  make(chan struct{}),
	}
}

func (a *Aggregator) Record() chan<- Shot {
	return a.shots
}

func (a *Aggregator) Stop() {
	close(a.stop)
}

func (a *Aggregator) TotalRequests() uint64 {
	return a.totalReqs
}

func (a *Aggregator) TotalErrors() uint64 {
	return a.totalErrs
}

func (a *Aggregator) ErrorRate() float64 {
	return a.lastErrRate
}

func (a *Aggregator) P99() time.Duration {
	return a.lastP99
}

func (a *Aggregator) Run() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-a.stop:
			return

		case s := <-a.shots:
			a.totalReqs++
			if s.Code >= 400 {
				a.totalErrs++
			}
			a.latencies = append(a.latencies, s.Latency)

		case <-ticker.C:
			fmt.Print("\033[H\033[2J")

			if len(a.latencies) > 0 {
				sort.Slice(a.latencies, func(i, j int) bool {
					return a.latencies[i] < a.latencies[j]
				})

				idx := int(float64(len(a.latencies)) * 0.99)
				a.lastP99 = a.latencies[idx]
			}

			if a.totalReqs > 0 {
				a.lastErrRate = (float64(a.totalErrs) / float64(a.totalReqs)) * 100
			}

			fmt.Printf("--- IoT Cannon Terminal ---\n")
			fmt.Printf("Total Requests: %d\n", a.totalReqs)
			fmt.Printf("Error Rate:     %.2f%%\n", a.lastErrRate)
			fmt.Printf("P99 Latency:    %s\n", a.lastP99)
			fmt.Printf("Window Size:    %d\n", len(a.latencies))

			a.latencies = a.latencies[:0]
		}
	}
}
