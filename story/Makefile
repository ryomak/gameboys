# 物語ゲーム用 Makefile

GAME_NAME = story
OUTPUT = ../bin/$(GAME_NAME).gba
TINYGO = tinygo
TARGET = gameboy-advance
MAIN = main.go
BRIDGE = $(CURDIR)/bridge/bridge.lua

# デフォルトターゲット
.PHONY: all
all: build

# ビルド
.PHONY: build
build:
	@echo "Building $(GAME_NAME)..."
	@mkdir -p ../bin
	$(TINYGO) build -o $(OUTPUT) -target=$(TARGET) -opt=z $(MAIN)
	@echo "Build complete: $(OUTPUT)"

# ハードウェアに依存しない部分のテスト
.PHONY: test
test:
	go vet ./...
	go test ./...

# テストと ROM のビルドをまとめて実行
.PHONY: check
check: test build

# 往復確認の相手になる補助プログラムを起動
.PHONY: storyd
storyd:
	go run ./cmd/storyd

# ビルドし、Lua を付けてエミュレータで実行（--script は mGBA 0.11.0 以上が必要）
.PHONY: run
run: build
	@echo "Running $(GAME_NAME) with mGBA..."
	@if command -v mgba-qt >/dev/null 2>&1; then \
		mgba-qt --script $(BRIDGE) $(OUTPUT); \
	elif command -v mgba >/dev/null 2>&1; then \
		mgba --script $(BRIDGE) $(OUTPUT); \
	else \
		echo "Error: mGBA not found. Please install mGBA."; \
		exit 1; \
	fi

# クイックビルド（最適化なし、高速コンパイル）
.PHONY: quick
quick:
	@echo "Quick building $(GAME_NAME)..."
	@mkdir -p ../bin
	$(TINYGO) build -o $(OUTPUT) -target=$(TARGET) $(MAIN)
	@echo "Quick build complete: $(OUTPUT)"

# クリーンアップ
.PHONY: clean
clean:
	@echo "Cleaning $(GAME_NAME)..."
	@rm -f $(OUTPUT)
	@echo "Clean complete"

# サイズ確認
.PHONY: size
size: build
	@echo "ROM size:"
	@ls -lh $(OUTPUT) | awk '{print $$5 " " $$9}'
	@echo ""
	@echo "Detailed size:"
	@du -h $(OUTPUT)

# ヘルプ
.PHONY: help
help:
	@echo "GBA Story Game Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build    - Build the game ROM"
	@echo "  make test     - Run go vet and go test"
	@echo "  make check    - Run tests and build the ROM"
	@echo "  make storyd   - Start the helper program on 127.0.0.1"
	@echo "  make run      - Build and run with mGBA 0.11.0+ and the Lua bridge"
	@echo "  make quick    - Quick build (no optimization)"
	@echo "  make clean    - Remove built files"
	@echo "  make size     - Show ROM size"
	@echo "  make help     - Show this help message"
