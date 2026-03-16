# iot-cannon

A load testing tool for spatial data pipelines. 

Most load testers just fire static HTTP requests. This one spawns a "crowd" of independent devices, each with their own X/Y state, running random walks, and hitting your API. It’s useful for testing how your backend handles stateful, high-velocity traffic.

## How to use

1. **Fire up the target server (dummy):**
   `go run cmd/dummy/main.go`

2. **Fire the cannon:**
   `go run cmd/cannon/main.go --target http://localhost:8080/ingest --devices 2000`

It prints a live dashboard to your terminal so you can see if your API is keeping up or dying under load.

## Notes
* Written in Go.
* Spawns 1 goroutine per device. They don't fight over global locks, so the client won't bottleneck your test.