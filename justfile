# Git for Windows Bash, because plain `bash` can start WSL instead.
set windows-shell := ["C:/Program Files/Git/bin/bash.exe", "-c"]
set shell := ["bash", "-c"]

env := ". scripts/dev-env.sh &&"

# List the recipes
default:
    @just --list

# Run every check that CI runs
[parallel]
check: check-go check-content check-api check-frontend check-scripts check-secrets

# Vet, lint and test the Go code
check-go:
    {{env}} go vet ./... && golangci-lint run && go test ./...

# Validate content files
check-content:
    {{env}} go run ./tools/content-check

# Lint the API contract
check-api:
    cd frontend && npm run -s lint:api

# Lint, type-check, test and build the frontend
check-frontend:
    cd frontend && npm run -s lint && npm test && npm run -s build

# Test the setup scripts of this system
[unix]
check-scripts:
    bash scripts/tests/run.sh

# Test the setup scripts of this system
[windows]
check-scripts:
    powershell -NoProfile -ExecutionPolicy Bypass -File scripts/tests/run.ps1

# Scan the Git history for secrets
check-secrets:
    {{env}} gitleaks git --no-banner --redact

# Regenerate code from the API contract
generate:
    cd frontend && npm run -s generate
    {{env}} go generate ./backend/internal/api

# Regenerate the database code from the SQL queries
generate-db:
    {{env}} go generate ./backend/internal/store

# Start the frontend with mock data
dev-mock:
    cd frontend && npm run dev:mock

# Format all code
format:
    {{env}} gofmt -w backend internal tools schemas && cd frontend && npm run -s format
