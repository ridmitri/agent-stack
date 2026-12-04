GO ?= go
GOFMT ?= gofmt
PLATFORMS :=  darwin/arm64 # linux/amd64 linux/arm64 darwin/amd64 windows/amd64

.PHONY: all build binaries test vet clean check fmt-check lint modernize-check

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

check: fmt-check lint vet test modernize-check

fmt-check:
	@set -eu; \
	if ! unformatted=$$(find . -type d \( -name .git -o -name vendor -o -name bin -o -name ignore \) -prune -o -type f -name '*.go' -exec $(GOFMT) -l {} +); then \
		echo 'gofmt check failed to inspect Go files' >&2; \
		exit 1; \
	fi; \
	if [ -n "$$unformatted" ]; then \
		printf '%s\n' "$$unformatted"; \
		echo 'Go files need formatting; run gofmt on the listed files and review the diff' >&2; \
		exit 1; \
	fi

lint:
	$(GO) run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...

modernize-check:
	$(GO) fix -diff ./...

clean:
	rm -rf bin
