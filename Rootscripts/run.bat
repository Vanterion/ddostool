@echo off
REM Cr. Vanterion
setlocal
cd /d "%~dp0"

if not exist ddos.exe (
    call install.bat
    exit /b 0
)

:loop
if "%~1"=="" (
    ddos.exe
) else (
    ddos.exe %*
)
goto loop
