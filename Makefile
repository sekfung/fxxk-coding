# Makefile for coding2gitea

.PHONY: build clean install test help

# 默认目标
all: build

# 构建二进制文件
build:
	@echo "Building coding2gitea..."
	go build -o coding2gitea main.go
	@echo "Build completed: coding2gitea"

# 构建Windows可执行文件
build-windows:
	@echo "Building coding2gitea for Windows..."
	GOOS=windows GOARCH=amd64 go build -o coding2gitea.exe main.go
	@echo "Build completed: coding2gitea.exe"

# 构建Linux可执行文件
build-linux:
	@echo "Building coding2gitea for Linux..."
	GOOS=linux GOARCH=amd64 go build -o coding2gitea-linux main.go
	@echo "Build completed: coding2gitea-linux"

# 构建macOS可执行文件
build-darwin:
	@echo "Building coding2gitea for macOS..."
	GOOS=darwin GOARCH=amd64 go build -o coding2gitea-darwin main.go
	@echo "Build completed: coding2gitea-darwin"

# 构建所有平台
build-all: build-windows build-linux build-darwin

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# 运行测试
test:
	@echo "Running tests..."
	go test -v ./...

# 运行测试并生成覆盖率报告
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# 代码质量检查
vet:
	@echo "Running go vet..."
	go vet ./...

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 运行所有检查
check: fmt vet test
	@echo "All checks passed!"

# 清理构建文件
clean:
	@echo "Cleaning build files..."
	rm -f coding2gitea coding2gitea.exe coding2gitea-linux coding2gitea-darwin

# 安装到系统
install: build
	@echo "Installing coding2gitea..."
	go install

# 显示帮助
help:
	@echo "Available targets:"
	@echo "  build         - Build the binary for current platform"
	@echo "  build-windows - Build for Windows"
	@echo "  build-linux   - Build for Linux"
	@echo "  build-darwin  - Build for macOS"
	@echo "  build-all     - Build for all platforms"
	@echo "  deps          - Install dependencies"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  vet           - Run go vet"
	@echo "  fmt           - Format code"
	@echo "  check         - Run all checks (fmt, vet, test)"
	@echo "  clean         - Clean build files"
	@echo "  install       - Install to system"
	@echo "  help          - Show this help"