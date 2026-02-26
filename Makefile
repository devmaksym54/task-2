.PHONY: build test test-coverage migrate worker clean

build:
	go build -o bin/migrate ./cmd/migrate
	go build -o bin/worker ./cmd/worker

test:
	go test ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

migrate: build
	./bin/migrate

worker: build
	./bin/worker

clean:
	rm -rf bin/
