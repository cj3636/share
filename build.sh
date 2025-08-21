#!/usr/bin/env bash
set -euo pipefail

# Build UI and backend, run tests, and produce binaries
# Usage: ./build.sh [dev|prod]
MODE="${1:-dev}"

echo "==> Install UI deps"
npm ci --prefix ui

echo "==> Build UI (Vite)"
npm run build --prefix ui

echo "==> Go mod download"
go mod download

echo "==> Run Go tests"
go test -v ./...

if [ "$MODE" = "prod" ]; then
  echo "==> Building production binary (static)"
  CGO_ENABLED=0 GOOS=$(go env GOOS) GOARCH=$(go env GOARCH) go build -ldflags "-s -w" -o share .
else
  echo "==> Building dev binary"
  go build -o share .
fi

echo "==> Done"
