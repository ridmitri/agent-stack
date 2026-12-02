# Gain Control 

## Safe development commands

- Build the native binary: `make build`.
- Build supported platform binaries: `make binaries` (outputs under `bin/<os>/<arch>/`).
- Build the scratch Docker image after `make binaries`; it packages the matching Linux `gain` binary as `/gain`.
- Run all non-mutating local validation: `make check` (formatting, Staticcheck, vet, tests, and modernization preview).
- Run tests: `make test`.
- Run Go vet: `make vet`.
- Remove generated binaries: `make clean`.

The module requires Go 1.27.3 or newer. The first `make check` lint run may
download pinned Staticcheck v0.8.2 into the Go module cache. `make check` does
not write source files, install executables, update application dependencies,
or rebuild `bin/gain`. Review any `gofmt -d` or `go fix -diff ./...` output
before deliberately applying fixes, then rerun `make check`.

Build outputs are written under `bin/`.

## Structure

- `cmd/` contains Cobra command construction and top-level commands.
- `main.go` is the `gain` executable entry point.
- The Go module is local to this repository and uses the module path `gain`.

## Guardrails

Do not add tests to `main.go`
