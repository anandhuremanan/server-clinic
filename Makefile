run:
	go run cmd/server/main.go

build:
	go build -o bin/server ./cmd/server

test:
	go test ./...

fmt:
	go fmt ./...

lint:
	golangci-lint run