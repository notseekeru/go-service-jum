BINARY_NAME=go-service-jum

.PHONY: run build test fmt tidy clean

run:
	go run .

build:
	go build -o .bin/$(BINARY_NAME) .

test:
	go test -v ./...

fmt:
	gofmt -s -w .

tidy:
	go mod tidy

clean:
	rm -rf .bin/
