#!/usr/bin/env bash
set -euo pipefail

APP_NAME="${APP_NAME:-gin-mysql-api}"
mkdir -p dist

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" \
  -o "dist/${APP_NAME}-linux-amd64" ./cmd/api

CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" \
  -o "dist/${APP_NAME}-windows-amd64.exe" ./cmd/api

