package main

import (
	"io"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/ingest", ingestHandler)
	log.Println("Dummy server listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("failed: %v", err)
	}
}

func ingestHandler(w http.ResponseWriter, r *http.Request) {
	io.Copy(io.Discard, r.Body)
	r.Body.Close()

	chance := rand.Intn(100)

	if chance < 90 {
		w.WriteHeader(http.StatusOK)
		return
	}

	if chance < 99 {
		delay := 100 + rand.Intn(201)
		time.Sleep(time.Duration(delay) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusInternalServerError)
}