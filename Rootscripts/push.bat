@echo off
REM Cr. Vanterion
setlocal
cd /d "%~dp0"
if "%~1"=="" (set MSG=update) else (set MSG=%*)
git init >nul 2>nul
git add -A
git commit -m "%MSG%"
if errorlevel 1 ( echo [!] nothing to commit & pause & exit /b 1 )
git remote | findstr origin >nul
if errorlevel 1 (
    echo [!] no remote — first push:
    echo     git remote add origin https://github.com/USER/REPO.git
    echo     git branch -M main
    echo     git push -u origin main
    pause & exit /b 0
)
git push
pause
