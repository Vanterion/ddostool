@echo off
REM Cr. Vanterion
setlocal enabledelayedexpansion
cd /d "%~dp0"

echo ====================================
echo  ddostool installer (Windows)
echo ====================================
echo.

where go >nul 2>nul
if errorlevel 1 (
    echo [*] Installing Go via winget...
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    if errorlevel 1 ( echo [!] Go install failed & pause & exit /b 1 )
    set "PATH=%PATH%;C:\Program Files\Go\bin"
)

echo [*] go mod tidy...
go mod tidy
if errorlevel 1 ( echo [!] go mod tidy failed & pause & exit /b 1 )

echo [*] building ddos.exe...
go build -trimpath -ldflags "-s -w" -o ddos.exe ./cmd/ddos
if errorlevel 1 ( echo [!] build failed & pause & exit /b 1 )

if exist requirements.txt (
    where python >nul 2>nul
    if not errorlevel 1 (
        echo [*] installing requirements.txt...
        python -m pip install --upgrade pip >nul 2>nul
        python -m pip install -r requirements.txt
    )
)

echo.
echo [+] Install complete — launching menu...
echo.
call run.bat
