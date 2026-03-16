.PHONY: run-server run-cannon test build clean

# The default target
all: build

# Run the dummy target server
run-server:
	go run cmd/dummy/main.go

# Run the cannon load generator
run-cannon:
	go run cmd/cannon/main.go --target http://localhost:8080/ingest --devices 5000

# Currently no tests exist but I'll prolly add them later on if I don't forget
# test:
# 	go test -v ./...

# Build the binaries
build:
	go build -o bin/cannon cmd/cannon/main.go
	go build -o bin/dummy cmd/dummy/main.go

# Clean up the build
clean:
	rm -rf bin/
