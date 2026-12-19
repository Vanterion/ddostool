@echo off
REM Cr. Vanterion
setlocal
cd /d "%~dp0"
if not exist dist mkdir dist
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w" -o dist\ddos-windows-amd64.exe .\cmd\ddos
set GOOS=linux
set GOARCH=amd64
go build -trimpath -ldflags "-s -w" -o dist\ddos-linux-amd64 .\cmd\ddos
set GOARCH=arm64
go build -trimpath -ldflags "-s -w" -o dist\ddos-linux-arm64 .\cmd\ddos
set GOOS=darwin
set GOARCH=amd64
go build -trimpath -ldflags "-s -w" -o dist\ddos-darwin-amd64 .\cmd\ddos
set GOARCH=arm64
go build -trimpath -ldflags "-s -w" -o dist\ddos-darwin-arm64 .\cmd\ddos
dir dist
pause
