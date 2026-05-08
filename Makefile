export PATH := /usr/local/go/bin:/home/joke/go/bin:/usr/bin:/bin:$(PATH)

.PHONY: test lint build

test:
	go test -race ./...

lint:
	golangci-lint run

build:
	mkdir -p bin/
	go build -o bin/ ./cmd/...
