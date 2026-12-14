.PHONY: build test vet tidy run

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

tidy:
	go mod tidy

run:
	go run ./examples/chat
