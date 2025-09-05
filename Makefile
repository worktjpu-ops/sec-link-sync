.PHONY: build clean run-server run-client test init-db

# 构建项目
build:
	@echo "Building server..."
	@go build -o bin/server cmd/server/main.go
	@echo "Building client..."
	@go build -o bin/client cmd/client/main.go
	@echo "Build complete"

# 清理构建文件
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete"

# 运行服务器
run-server:
	@go run cmd/server/main.go

# 运行客户端
run-client:
	@go run cmd/client/main.go

# 运行测试
test:
	@echo "Running tests..."
	@go test ./...
	@echo "Tests complete"

# 初始化数据库
init-db:
	@echo "Initializing database..."
	@psql -U postgres -f scripts/init_db.sql
	@echo "Database initialized"

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	@go mod tidy
	@echo "Dependencies downloaded"

# 格式化代码
fmt:
	@go fmt ./...

# 静态检查
lint:
	@golangci-lint run

# 帮助信息
help:
	@echo "Available commands:"
	@echo "  build       - Build server and client"
	@echo "  clean       - Clean build files"
	@echo "  run-server  - Run server"
	@echo "  run-client  - Run client"
	@echo "  test        - Run tests"
	@echo "  init-db     - Initialize database"
	@echo "  deps        - Download dependencies"
	@echo "  fmt         - Format code"
	@echo "  lint        - Run linter"
	@echo "  help        - Show this help"