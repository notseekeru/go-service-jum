BINARY_NAME=go-service-jum

.PHONY: run build test fmt tidy clean

run:
	DATABASE_URL="postgres://jum-db:jum-secret@localhost:5432/jum-db?sslmode=disable" go run ./src

build:
	go build -o .bin/$(BINARY_NAME) ./src

test:
	go test -v ./...

fmt:
	gofmt -s -w ./src

tidy:
	go mod tidy

clean:
	rm -rf .bin/

up:
	docker-compose up -d

down:
	docker-compose down
