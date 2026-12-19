.PHONY: all build run test bench lint clean

BINARY := bin/meshboard

all: build

build:
	go build -trimpath -o $(BINARY) ./cmd/meshboard

run: build
	./$(BINARY)

test:
	go test -race -v ./...

bench:
	go test -bench=. -benchmem ./internal/crdt

lint:
	go vet ./...

clean:
	rm -rf bin dist build coverage.txt
