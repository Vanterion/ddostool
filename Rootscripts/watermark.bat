@echo off
REM Cr. Vanterion
setlocal enabledelayedexpansion
cd /d "%~dp0"
set WM=Cr. Vanterion
echo [*] Watermarking with "%WM%"...

for /r %%f in (*.go) do (
    findstr /C:"%WM%" "%%f" >nul 2>nul
    if errorlevel 1 (
        > "%%f.tmp" echo // %WM%
        type "%%f" >> "%%f.tmp"
        move /Y "%%f.tmp" "%%f" >nul
    )
)
for /r %%f in (*.yml *.yaml) do (
    findstr /C:"%WM%" "%%f" >nul 2>nul
    if errorlevel 1 (
        > "%%f.tmp" echo # %WM%
        type "%%f" >> "%%f.tmp"
        move /Y "%%f.tmp" "%%f" >nul
    )
)
if exist README.md (
    findstr /C:"%WM%" README.md >nul 2>nul
    if errorlevel 1 (
        >> README.md echo.
        >> README.md echo ---
        >> README.md echo *© %WM% — ddostool*
    )
)
echo [+] Done.
pause
