.PHONY: all build build-web build-go run test clean

all: build

build-web:
	cd web && npm install && npm run build

build-go:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/fasy-media ./cmd/server

build: build-web build-go

run:
	go run ./cmd/server

test:
	go test -v ./...

clean:
	rm -rf bin/ web/dist/
