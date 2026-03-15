.PHONY: build test lint clean

BINARY=github-activity

build:
	go build -o $(BINARY) .

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY)
