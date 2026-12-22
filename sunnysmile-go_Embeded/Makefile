.PHONY: run build build-linux vet test seed

run:
	go run ./cmd/server

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o sunnysmile.exe ./cmd/server

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o sunnysmile ./cmd/server

vet:
	go vet ./...

test:
	go test -race ./...

seed:
	go run ./cmd/server -seed-admin
