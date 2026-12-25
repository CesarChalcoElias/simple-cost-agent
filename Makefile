.PHONY: help test test-v test-race cover clean

PKG ?= ./...
FLAGS ?= 
COVER_FILE ?= coverage.out

help:
	@echo "Available targets:"
	@echo "  test        - Run tests"
	@echo "  test-v      - Run tests with verbose output"
	@echo "  test-race   - Run tests with race detection"
	@echo "  cover       - Run tests and generate coverage report"
	@echo "  clean       - Remove coverage report file"
	@echo ""

test:
	@go test $(PKG) $(FLAGS)

test-v:
	@go test -v -count=1 $(PKG) $(FLAGS)

test-race:
	@go test -race -timeout=1m $(PKG) $(FLAGS)

cover:
	@go test -coverprofile=$(COVER_FILE) $(PKG)
	@go tool cover -func=$(COVER_FILE)

clean:
	@rm -f $(COVER_FILE) 
