.PHONY: all build vet test tidy install clean help
.SHELL := /bin/bash
.SHELLFLAGS := -ec

BIN_DIR := ./bin

all: build

# Tools with their own go.mod (GUI/cgo or pinned deps) are excluded
# from the root module and built via the go workspace (see go.work)
# or from within their own directory.
SUBMODS := compres domaintree ghtool html-tool paster webpaste

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/ ./...

vet:
	go vet ./...
	@for m in $(SUBMODS); do \
		if [ "$$m" = "paster" ] && ! pkg-config --exists gtk+-3.0 2>/dev/null; then \
			echo "skip $$m (gtk+-3.0 not installed)"; continue; \
		fi; \
		if [ -d $$m ]; then (cd $$m && go vet ./...); fi \
	done

test:
	go test ./...
	@for m in $(SUBMODS); do \
		if [ "$$m" = "paster" ] && ! pkg-config --exists gtk+-3.0 2>/dev/null; then \
			echo "skip $$m (gtk+-3.0 not installed)"; continue; \
		fi; \
		if [ -d $$m ]; then (cd $$m && go test ./...); fi \
	done

tidy:
	go mod tidy
	@for m in $(SUBMODS); do \
		if [ -f $$m/go.mod ]; then (cd $$m && go mod tidy); fi \
	done

# Install binaries to $GOBIN (no sudo, no blind cp of every executable file)
install:
	go install ./...

clean:
	rm -rf $(BIN_DIR) ./out
	find . -maxdepth 2 -name '*.test' -delete

help:
	@echo "targets: build vet test tidy install clean"
