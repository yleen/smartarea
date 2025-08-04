# Makefile for Smart Property Backend

# Go相关变量
GO_VERSION := 1.21
BINARY_NAME := smart-property
MAIN_PATH := cmd/server/main.go

# 项目相关变量
PROJECT_NAME := smart-property-backend
VERSION := 1.0.0

# 目录变量
BUILD_DIR := build
LOGS_DIR := logs

.PHONY: help build run clean test deps fmt lint docker

# 默认目标
all: build

# 显示帮助信息
help:
	@echo "Smart Property Backend Makefile"
	@echo ""
	@echo "Available commands:"
	@echo "  help     - Show this help message"
	@echo "  deps     - Install dependencies"
	@echo "  build    - Build the application"
	@echo "  run      - Run the application"
	@echo "  dev      - Run in development mode"
	@echo "  clean    - Clean build files"
	@echo "  test     - Run tests"
	@echo "  fmt      - Format code"
	@echo "  lint     - Run linter"
	@echo "  docker   - Build docker image"

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# 构建应用
build: deps
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

# 运行应用
run: build
	@echo "Running $(BINARY_NAME)..."
	@mkdir -p $(LOGS_DIR)
	./$(BUILD_DIR)/$(BINARY_NAME)

# 开发模式运行
dev:
	@echo "Running in development mode..."
	@mkdir -p $(LOGS_DIR)
	go run $(MAIN_PATH)

# 清理构建文件
clean:
	@echo "Cleaning build files..."
	rm -rf $(BUILD_DIR)
	rm -rf $(LOGS_DIR)
	go clean

# 运行测试
test:
	@echo "Running tests..."
	go test -v ./...

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 运行linter
lint:
	@echo "Running linter..."
	golangci-lint run

# 构建Docker镜像
docker:
	@echo "Building Docker image..."
	docker build -t $(PROJECT_NAME):$(VERSION) .
	docker tag $(PROJECT_NAME):$(VERSION) $(PROJECT_NAME):latest

# Windows构建
build-windows: deps
	@echo "Building for Windows..."
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME).exe $(MAIN_PATH)

# Linux构建
build-linux: deps
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-linux $(MAIN_PATH)

# macOS构建
build-macos: deps
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME)-macos $(MAIN_PATH)

# 交叉编译所有平台
build-all: build-windows build-linux build-macos

# 创建必要的目录
setup:
	@echo "Setting up project directories..."
	@mkdir -p $(BUILD_DIR)
	@mkdir -p $(LOGS_DIR)
	@mkdir -p config
	@echo "Setup complete!"
