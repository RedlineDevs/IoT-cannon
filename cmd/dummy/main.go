package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync/atomic"
	"time"
)

var reqCount atomic.Uint64

func main() {
	http.HandleFunc("/ingest", ingestHandler)
	http.HandleFunc("/health", healthHandler)
	log.Println("Dummy server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("failed: %v", err)
	}
}

func ingestHandler(w http.ResponseWriter, r *http.Request) {
	reqCount.Add(1)
	io.Copy(io.Discard, r.Body)
	r.Body.Close()

	chance := rand.Intn(100)

	if chance < 90 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok", "message":"Ingested fast"}`)
		return
	}

	if chance < 99 {
		delay := 100 + rand.Intn(201)
		time.Sleep(time.Duration(delay) * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok", "message":"Ingested slow", "delay":%d}`, delay)
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"total_requests": %d}`, reqCount.Load())
}