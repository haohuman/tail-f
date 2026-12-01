.PHONY: build test install

build:
	go build -o tail-f .

test:
	go test ./...

install:
	go install .
