# FRP Admin Makefile

# 变量定义
APP_NAME := frp-admin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(BUILD_DATE)"

# Go 命令
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# 目录
BUILD_DIR := ./build
DIST_DIR := ./dist
CMD_DIR := ./cmd/server
WEB_DIR := ./web

# 目标平台
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64

.PHONY: all build clean test deps fmt vet lint run docker help

# 默认目标
all: clean deps build

# 安装依赖
deps:
	@echo "==> Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# 构建前端
build-web:
	@echo "==> Building web..."
	@cd $(WEB_DIR) && npm run build

# 复制前端文件到 embed 目录
embed-web: build-web
	@echo "==> Copying web assets for embedding..."
	@rm -rf $(CMD_DIR)/web
	@mkdir -p $(CMD_DIR)/web/dist
	@cp -r $(WEB_DIR)/dist/* $(CMD_DIR)/web/dist/

# 构建当前平台
build: embed-web
	@echo "==> Building $(APP_NAME) $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)
	@echo "==> Built: $(BUILD_DIR)/$(APP_NAME)"
	@rm -rf $(CMD_DIR)/web

# 构建所有平台
build-all: embed-web $(PLATFORMS)

$(PLATFORMS): embed-web
	@echo "==> Building for $@..."
	@mkdir -p $(DIST_DIR)
	@GOOS=$(word 1,$(subst /, ,$@)) GOARCH=$(word 2,$(subst /, ,$@)) \
		$(GOBUILD) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-$(subst /,-,$@)$(if $(findstring windows,$(word 1,$(subst /, ,$@))),.exe,) $(CMD_DIR)
	@rm -rf $(CMD_DIR)/web

# 清理
clean:
	@echo "==> Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR) $(DIST_DIR)

# 测试
test:
	@echo "==> Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	@echo "==> Coverage report:"
	$(GOCMD) tool cover -func=coverage.out

# 基准测试
bench:
	@echo "==> Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# 格式化代码
fmt:
	@echo "==> Formatting code..."
	$(GOCMD) fmt ./...

# 静态检查
vet:
	@echo "==> Running go vet..."
	$(GOCMD) vet ./...

# 使用 golangci-lint 检查
lint:
	@echo "==> Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed, skipping..."; \
	fi

# 检查所有
 check: fmt vet lint test

# 开发运行（需要单独启动前端开发服务器）
dev:
	@echo "==> Running backend in development mode..."
	@echo "Note: Run 'cd web && npm run dev' in another terminal for frontend development"
	$(GOCMD) run $(CMD_DIR) --config ./configs/config.yaml

# 生产运行
run: build
	@echo "==> Running in production mode..."
	$(BUILD_DIR)/$(APP_NAME) --config ./configs/config.yaml

# Docker 构建
docker:
	@echo "==> Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest

# 发布
elease: clean build-all
	@echo "==> Creating release..."
	@mkdir -p $(DIST_DIR)/release
	@for f in $(DIST_DIR)/$(APP_NAME)-*; do \
		if [ -f "$$f" ]; then \
			zip -j "$(DIST_DIR)/release/$$(basename $$f).zip" "$$f" README.md LICENSE configs/*.yaml configs/*.toml 2>/dev/null || true; \
		fi; \
	done
	@echo "==> Release packages created in $(DIST_DIR)/release/"

# 生成代码
generate:
	@echo "==> Generating code..."
	$(GOCMD) generate ./...

# 安全扫描
security:
	@echo "==> Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not installed, run: go install github.com/securego/gosec/v2/cmd/gosec@latest"; \
	fi

# 帮助
help:
	@echo "FRP Admin - Available targets:"
	@echo ""
	@echo "  make deps      - Install dependencies"
	@echo "  make build     - Build for current platform"
	@echo "  make build-all - Build for all platforms"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make test      - Run tests"
	@echo "  make bench     - Run benchmarks"
	@echo "  make fmt       - Format code"
	@echo "  make vet       - Run go vet"
	@echo "  make lint      - Run linter"
	@echo "  make check     - Run all checks (fmt, vet, lint, test)"
	@echo "  make dev       - Run in development mode"
	@echo "  make run       - Build and run"
	@echo "  make docker    - Build Docker image"
	@echo "  make release   - Create release packages"
	@echo "  make security  - Run security scan"
	@echo "  make help      - Show this help"
