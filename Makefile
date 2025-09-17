.PHONY: build

LATEST_VERSION := $(shell git fetch --tags > /dev/null 2>&1 && git describe --tags --always)
COMMIT_HASH := $(shell git rev-parse HEAD)

.PHONY: fmt
fmt:
	go fmt ./...

.PHONY: vet
vet:
	@echo "go vet ./..."
	@go vet ./...

.PHONY: test
test:
	@echo "go test ./..."
	@go test $(shell go list ./... | grep -v /test)

.PHONY: build
build: fmt vet
	go build -ldflags=" \
	-X 'github.com/tommy/dex-push/cmd.Version=$(LATEST_VERSION)' \
	-X 'github.com/tommy/dex-push/cmd.Commit=$(COMMIT_HASH)'" \
	-o bin/dex-push .

linux:
	GOOS=linux GOARCH=amd64 go build -ldflags=" \
	-X 'github.com/tommy/dex-push/cmd/version.Version=$(LATEST_VERSION)' \
	-X 'github.com/tommy/dex-push/cmd/version.Commit=$(COMMIT_HASH)'" \
	-o bin/dex-push-linux .
