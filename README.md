# iot-cannon

A load testing tool for spatial data pipelines. 

Most load testers just fire static HTTP requests. This one spawns a "crowd" of independent devices, each with their own X/Y state, running random walks, and hitting your API. It’s useful for testing how your backend handles stateful, high-velocity traffic.

## How to use

1. **Fire up the target server (dummy):**
   `make run-server`

2. **Fire the cannon:**
   `make run-cannon`

### Flags (Manual Run)
If running directly via `go run cmd/cannon/main.go`, these are available:
* `-target` (string): The URL you are shooting at. (Required)
* `-devices` (int): How many concurrent devices to simulate. Default is `10`.
* `-rate` (duration): How often each device fires a request (e.g., `1s`, `500ms`, `2m`). Default is `1s`.

It prints a live dashboard to your terminal so you can see if your API is keeping up or dying under load.

## Notes
* Written in Go.
* Spawns 1 goroutine per device. They don't fight over global locks, so the client won't bottleneck your test.