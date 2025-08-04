@echo off
echo Smart Property Backend Startup Script
echo ======================================

REM 检查Go是否安装
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo Error: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    pause
    exit /b 1
)

echo Go version:
go version

REM 创建必要的目录
if not exist "logs" mkdir logs
if not exist "build" mkdir build

echo.
echo Installing dependencies...
go mod tidy

echo.
echo Building application...
go build -o build\smart-property.exe cmd\server\main.go

if %errorlevel% neq 0 (
    echo Error: Build failed
    pause
    exit /b 1
)

echo.
echo Build successful!
echo.
echo To run the application:
echo 1. Make sure MySQL is running
echo 2. Update config\config.yaml with your database settings
echo 3. Run: build\smart-property.exe
echo.
echo Or use: go run cmd\server\main.go
echo.
pause
