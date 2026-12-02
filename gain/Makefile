GO ?= go
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: all build binaries test vet clean

all: build test vet

build:
	mkdir -p bin
	$(GO) build -o bin/gain .

binaries:
	@set -eu; \
	for platform in $(PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		output="bin/$$os/$$arch/gain"; \
		if [ "$$os" = windows ]; then output="$$output.exe"; fi; \
		mkdir -p "$$(dirname "$$output")"; \
		CGO_ENABLED=0 GOOS="$$os" GOARCH="$$arch" $(GO) build -o "$$output" .; \
	done

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf bin
