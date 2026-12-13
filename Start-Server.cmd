@echo off
chcp 65001 >nul
cd /d "%~dp0"

if not exist "scaxe-server.exe" (
    echo [ERROR] scaxe-server.exe not found.
    echo         Build it first:  go build -o scaxe-server.exe ./cmd/server
    pause
    exit /b 1
)

echo Starting ArcServer ...
echo.
scaxe-server.exe %*

echo.
echo Server process exited.
pause
