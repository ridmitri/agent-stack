# Gain Control 

## Safe development commands

- Build the native binary: `make build`.
- Build supported platform binaries: `make binaries` (outputs under `bin/<os>/<arch>/`).
- Build the scratch Docker image after `make binaries`; it packages the matching Linux `gain` binary as `/gain`.
- Run tests: `make test`.
- Run Go vet: `make vet`.
- Remove generated binaries: `make clean`.

Build outputs are written under `bin/`. 

## Structure

- `cmd/` contains Cobra command construction and top-level commands.
- `main.go` is the `gain` executable entry point.
- The Go module is local to this repository and uses the module path `gains`.

## Guardrails

Do not add tests to `main.go`
