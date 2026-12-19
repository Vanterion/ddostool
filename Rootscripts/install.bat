@echo off
REM Cr. Vanterion
setlocal enabledelayedexpansion
cd /d "%~dp0"

echo ====================================
echo  ddostool installer (Windows — Go only)
echo ====================================
echo.

where go >nul 2>nul
if errorlevel 1 (
    echo [*] Installing Go via winget...
    winget install --id GoLang.Go -e --accept-source-agreements --accept-package-agreements
    set "PATH=%PATH%;C:\Program Files\Go\bin"
)
if errorlevel 1 ( echo [!] install failed & pause & exit /b 1 )

echo [*] go mod tidy...
go mod tidy
if errorlevel 1 ( echo [!] go mod tidy failed & pause & exit /b 1 )

echo [*] building ddos.exe...
go build -trimpath -ldflags "-s -w" -o ddos.exe ./cmd/ddos
if errorlevel 1 ( echo [!] build failed & pause & exit /b 1 )

echo.
echo [+] Install complete
echo     run.bat                                    menu
echo     run.bat nuke 1.2.3.4 80 --mode final
echo.
echo  [!] raw/amp need Linux — use WSL or Linux VM
echo.
pause
