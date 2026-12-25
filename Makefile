BINARY_NAME=gobacktest

.PHONY: build run test tidy

build:
	go build -o $(BINARY_NAME) ./cmd/gobacktest

run:
	go run ./cmd/gobacktest

test:
	go test -v -race ./...

tidy:
	go mod tidy