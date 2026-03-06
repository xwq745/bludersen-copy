BIN_NAME := blundersen

# Default build target
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

.PHONY: binary
binary:
	go build -o "./dist/$(GOOS)/$(GOARCH)/$(BIN_NAME)" ./cmd/$(BIN_NAME)

.PHONY: lint
lint:
	golangci-lint run