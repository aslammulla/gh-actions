# Golang GitHub Actions Demo

A small Gin REST API demonstrating a layered Go application and GitHub Actions CI.

## Requirements

- Go 1.24+
- Docker (optional)
- Git

## Run locally

```bash
go mod tidy
go run ./cmd/api
```

The API listens on `http://localhost:8080`.

## Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/users` | Create a user |
| GET | `/users` | List users |
| GET | `/users/:id` | Get a user |

Example:

```bash
curl -X POST http://localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Aslam","email":"aslam@example.com"}'
```

## Run tests and quality checks

```bash
go test ./...
go test -race -coverprofile=coverage.out ./...
go vet ./...
```

## Run with Docker

```bash
docker build -t golang-github-actions-demo .
docker run --rm -p 8080:8080 golang-github-actions-demo
```

## GitHub Actions

The workflow at `.github/workflows/go-ci.yml` runs on pushes and pull requests targeting `main` or `develop`. It checks formatting, runs `go vet` and Staticcheck, executes tests with the race detector and coverage, runs `govulncheck`, and builds the Docker image.

## Important

This sample uses an in-memory repository. Data is lost when the process stops. Replace it with a database-backed repository for production use. Before using the workflow in a production repository, review and pin third-party GitHub Actions to full commit SHAs according to your organization's supply-chain policy.
