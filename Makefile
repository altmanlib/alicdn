APPNAME := alicdn
VERSION_FILE := VERSION
VERSION_NUM := $(shell tr -d '[:space:]' < $(VERSION_FILE) 2>/dev/null)
VERSION ?= v$(VERSION_NUM)
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
GO_VERSION := $(shell go version | cut -d ' ' -f 3)

BUILD_DIR := build
DIST_DIR := dist

LDFLAGS := -s -w \
	-X 'main.Version=$(VERSION)' \
	-X 'main.BuildTime=$(BUILD_TIME)' \
	-X 'main.GoVersion=$(GO_VERSION)'

# os/arch pairs for release artifacts
RELEASE_TARGETS := \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64 \
	windows/amd64 \
	windows/arm64

.PHONY: all build build-linux build-darwin build-windows release-dist clean test fmt vet tidy help install info dev

all: clean build

help:
	@echo "阿里云 CDN 缓存刷新工具构建脚本"
	@echo ""
	@echo "可用命令:"
	@echo "  make build          - 构建当前平台的二进制文件"
	@echo "  make build-linux    - 构建 Linux 平台二进制"
	@echo "  make build-darwin   - 构建 macOS 平台二进制"
	@echo "  make build-windows  - 构建 Windows 平台二进制"
	@echo "  make release-dist   - 构建全部发布产物到 dist/"
	@echo "  make install        - 安装到本地 GOPATH/bin"
	@echo "  make test           - 运行测试"
	@echo "  make fmt            - 格式化代码"
	@echo "  make vet            - 静态分析"
	@echo "  make tidy           - 整理依赖"
	@echo "  make clean          - 清理构建文件"
	@echo "  make dev            - 快速开发构建"
	@echo "  make info           - 显示项目信息"
	@echo ""
	@echo "发版: ./scripts/release.sh [x.y.z]"

build:
	@mkdir -p $(BUILD_DIR)
	@echo "Building $(APPNAME) for $$(go env GOOS)/$$(go env GOARCH)..."
	@go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME) .
	@echo "Built: $(BUILD_DIR)/$(APPNAME)"

build-linux:
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-linux-amd64 .
	@GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-linux-arm64 .
	@echo "Linux builds done"

build-darwin:
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-darwin-amd64 .
	@GOOS=darwin GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-darwin-arm64 .
	@echo "Darwin builds done"

build-windows:
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-windows-amd64.exe .
	@GOOS=windows GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APPNAME)-windows-arm64.exe .
	@echo "Windows builds done"

# Multi-platform artifacts + checksums for GitHub Releases
release-dist:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)
	@set -e; \
	for target in $(RELEASE_TARGETS); do \
		os=$${target%/*}; \
		arch=$${target#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="$(DIST_DIR)/$(APPNAME)-$$os-$$arch$$ext"; \
		echo "Building $$out ..."; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o "$$out" .; \
	done
	@cd $(DIST_DIR) && sha256sum * > checksums.txt
	@echo "Release artifacts in $(DIST_DIR)/"

install:
	@go install -ldflags "$(LDFLAGS)" .
	@echo "Installed $(APPNAME)"

test:
	@go test -v ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

tidy:
	@go mod tidy

clean:
	@rm -rf $(BUILD_DIR) $(DIST_DIR)

info:
	@echo "name: $(APPNAME)"
	@echo "version: $(VERSION)"
	@echo "go: $(GO_VERSION)"
	@echo "build_time: $(BUILD_TIME)"
	@echo "targets: $(RELEASE_TARGETS)"

dev: fmt vet build
