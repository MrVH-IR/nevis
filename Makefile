# Makefile for the Nevis Go project

BINARY_NAME := nevis
CMD_PATH    := ./cmd/nevis
BUILD_DIR   := ./bin

.PHONY: all test test-race vet build clean help

all: test vet build

## Run all tests
test:
	go test ./...

## Run tests with race detector
test-race:
	go test -race ./...

## Run go vet
vet:
	go vet ./...

## Build the binary from cmd/nevis/main.go
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PATH)/main.go

## Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)

## Show available targets
help:
	@echo "Available targets:"
	@echo "  all        - test + vet + build"
	@echo "  test       - go test ./..."
	@echo "  test-race  - go test -race ./..."
	@echo "  vet        - go vet ./..."
	@echo "  build      - build binary from $(CMD_PATH)/main.go -> $(BUILD_DIR)/$(BINARY_NAME)"
	@echo "  clean      - remove build artifacts"