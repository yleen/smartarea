#!/bin/bash
echo "Smart Property Backend Startup Script"
echo "======================================"

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    echo "Please install Go from https://golang.org/dl/"
    exit 1
fi

echo "Go version:"
go version

# 创建必要的目录
mkdir -p logs
mkdir -p build

echo ""
echo "Installing dependencies..."
go mod tidy

echo ""
echo "Building application..."
go build -o build/smart-property cmd/server/main.go

if [ $? -ne 0 ]; then
    echo "Error: Build failed"
    exit 1
fi

echo ""
echo "Build successful!"
echo ""
echo "To run the application:"
echo "1. Make sure MySQL is running"
echo "2. Update config/config.yaml with your database settings"
echo "3. Run: ./build/smart-property"
echo ""
echo "Or use: go run cmd/server/main.go"
echo ""
