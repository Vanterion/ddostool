#!/usr/bin/env bash
# Cr. Vanterion
set -e
cd "$(dirname "$0")"

if ! command -v go >/dev/null; then
  if command -v apt >/dev/null; then
    sudo apt update && sudo apt install -y golang-go
  elif command -v brew >/dev/null; then
    brew install go
  else
    echo "install go: https://go.dev/dl/"; exit 1
  fi
fi

go mod tidy
go build -trimpath -ldflags "-s -w" -o ddos ./cmd/ddos
echo "[+] Install complete — launching menu..."
exec ./run.sh
