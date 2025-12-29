# Repository Guidelines

## Project Structure & Module Organization
- `cmd/shortlink` contains the main service CLI (`service`, `migrate`).
- `cmd/tests` is the test runner entrypoint used by the Docker test image.
- `pkg/shortlink` holds domain, application, and infrastructure layers.
- `pkg/tests` contains API and test-suite helpers.
- `api/server/**` holds OpenAPI specs; generated Go files live next to the YAML as `*.yaml.gen.go`.
- `docker/` contains container images; `bin/` is build output.

## Test changes
This project follow principle: build is enough to test changes
- `mise run all` - will build whole project and test it

## Build, Test, and Development Commands
Before any operations, setup tools:
- `mise trust`
- `mise install`
- `mise run all` - Build project

This repo uses `mise` tasks (see `mise.toml`):
- `mise run generate` — regenerate OpenAPI client/server code.
- `mise run modules` — run `go mod tidy`.
- `mise run build` — build `./bin/shortlink` from `cmd/shortlink`.
- `mise run test` — run `go test ./...`.
- `mise run lint` — run `golangci-lint run`.

Docker-based dev flow:
- `docker compose up shortlink-db-dev` — start MySQL container.
- `docker compose up shortlink-dev` — build and run the service container.
- `docker compose up tests-dev` — run containerized tests against the service.

## Coding Style & Naming Conventions
- Go 1.22; keep code `gofmt`-formatted.
- Package and file names are lowercase; tests use `*_test.go`.
- Keep API spec edits in `api/server/**` and regenerate code via `mise run generate`.

## Testing Guidelines
- Unit tests live alongside code (e.g., `pkg/shortlink/domain/tests`).
- API/integration helpers are under `pkg/tests`.
- Use `go test ./...` for full coverage; name tests `TestXxx` following Go conventions.

## Commit & Pull Request Guidelines
- Recent commits are short, descriptive, and often in Russian with a `master ` prefix. Match the existing style when adding history.
- PRs should explain the change, mention affected services (admin/shortlink), and note any required migrations or config updates.

## Configuration Notes
- Service config is environment-driven; see `cmd/shortlink/config.go` and `docker-compose.yml` for required vars.
