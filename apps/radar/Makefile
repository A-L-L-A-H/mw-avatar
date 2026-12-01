BINARY := bin/radar

.PHONY: build test run clean

build:
	@mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/radar

test:
	go test -race -v ./...

run:
	go run ./cmd/radar serve --addr 127.0.0.1:8787 --seed

clean:
	rm -rf bin
