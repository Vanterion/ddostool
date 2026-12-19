#!/usr/bin/env bash
# Cr. Vanterion
set -e
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/ddos-windows-amd64.exe ./cmd/ddos
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/ddos-linux-amd64 ./cmd/ddos
GOOS=linux   GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/ddos-linux-arm64 ./cmd/ddos
GOOS=darwin  GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/ddos-darwin-amd64 ./cmd/ddos
GOOS=darwin  GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/ddos-darwin-arm64 ./cmd/ddos
ls -la dist/
