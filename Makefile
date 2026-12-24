BIN := bin/kubectl-relay

.PHONY: build test install clean

build:
	go build -o $(BIN) ./cmd/kubectl-relay

test:
	go test ./...

# Puts kubectl-relay on PATH so `kubectl relay` works.
install:
	go install ./cmd/kubectl-relay

clean:
	rm -rf bin
