package network

import (
	"net/http"
	"time"
)

func NewClient(devices int) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        devices,
		MaxIdleConnsPerHost: devices,
		IdleConnTimeout:     90 * time.Second,
	}

	return &http.Client{
		Transport: transport,
	}
}
