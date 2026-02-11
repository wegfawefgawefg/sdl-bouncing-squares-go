.PHONY: run build test fmt vet tidy clean

# Prefer go from PATH; fall back to common Linux install location.
GO ?= $(shell command -v go 2>/dev/null)
ifeq ($(GO),)
GO := /usr/local/go/bin/go
endif

BIN_DIR := bin
BIN_NAME := bouncing-squares
MAIN_PKG := ./cmd/bouncing-squares

run:
	$(GO) run $(MAIN_PKG)

build:
	mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/$(BIN_NAME) $(MAIN_PKG)

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

tidy:
	$(GO) mod tidy

clean:
	rm -rf $(BIN_DIR)
