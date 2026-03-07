BINARY   := teach-me
CMD      := ./cmd/teachme
DIST_DIR := dist
WEB_DIR  := web

# Inject version info at link time
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE     := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: build test lint web-build dev clean vet docker-dev docker-app

## build: compile the Go binary (web assets must be built first — run web-build)
build:
	go build -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY) $(CMD)

## test: run all Go tests
test:
	go test ./...

## vet: run go vet
vet:
	go vet ./...

## lint: run golangci-lint (install from https://golangci-lint.run)
lint:
	golangci-lint run ./...

## web-build: build the React frontend into web/dist/
web-build:
	cd $(WEB_DIR) && npm ci && npm run build

## dev: start the Go binary in watch mode (requires air) + the Vite dev server
dev:
	(cd $(WEB_DIR) && npm run dev) & air -c .air.toml

## docker-dev: start the dev container — no local Go or Node required
docker-dev:
	docker compose -f docker/docker-compose.yml up dev

## docker-app: build and run the production container
docker-app:
	docker compose -f docker/docker-compose.yml up app --build

## clean: remove build artefacts
clean:
	rm -rf $(DIST_DIR) $(WEB_DIR)/dist

## help: print this help message
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
