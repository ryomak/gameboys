# 物語ゲーム用 Makefile

GAME_NAME = story
OUTPUT = ../bin/$(GAME_NAME).gba
TINYGO = tinygo
# スタックの配置を直した gameboy-advance。理由は target/story.ld にある
TARGET = target/story.json
MAIN = .
ROUNDTRIP_OUTPUT = ../bin/$(GAME_NAME)-roundtrip.gba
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

# 往復確認の ROM をビルド
.PHONY: build-roundtrip
build-roundtrip:
	@mkdir -p ../bin
	$(TINYGO) build -o $(ROUNDTRIP_OUTPUT) -target=$(TARGET) -opt=z ./cmd/roundtrip

# ハードウェアに依存しない部分のテスト
.PHONY: test
test:
	go vet ./...
	go test ./...

# テストと ROM のビルドをまとめて実行
.PHONY: check
check: test build build-roundtrip

# Claude API で物語を作る補助プログラムを起動（環境変数 ANTHROPIC_API_KEY が必要）
# 設定は STORYD_FLAGS で渡す。例: make storyd STORYD_FLAGS="-timeout 30s"
.PHONY: storyd
storyd:
	go run ./cmd/storyd $(STORYD_FLAGS)

# 料金のかからない偽物で答える補助プログラムを起動
.PHONY: storyd-fake
storyd-fake:
	go run ./cmd/storyd -mode fake $(STORYD_FLAGS)

# 往復確認の相手になる補助プログラムを起動
.PHONY: storyd-roundtrip
storyd-roundtrip:
	go run ./cmd/storyd -mode roundtrip $(STORYD_FLAGS)

# ビルドして即座にエミュレータで実行
.PHONY: run
run: build
	@echo "Running $(GAME_NAME) with mGBA..."
	@if command -v mgba-qt >/dev/null 2>&1; then \
		mgba-qt $(OUTPUT); \
	elif command -v mgba >/dev/null 2>&1; then \
		mgba $(OUTPUT); \
	else \
		echo "Error: mGBA not found. Please install mGBA."; \
		exit 1; \
	fi

# 往復確認の ROM を、Lua を付けて実行（--script は mGBA 0.11.0 以上が必要）
.PHONY: run-roundtrip
run-roundtrip: build-roundtrip
	@echo "Running the round-trip check with mGBA..."
	@if command -v mgba-qt >/dev/null 2>&1; then \
		mgba-qt --script $(BRIDGE) $(ROUNDTRIP_OUTPUT); \
	elif command -v mgba >/dev/null 2>&1; then \
		mgba --script $(BRIDGE) $(ROUNDTRIP_OUTPUT); \
	else \
		echo "Error: mGBA not found. Please install mGBA."; \
		exit 1; \
	fi

# 補助プログラムとつなぐ Lua を付けて実行（--script は mGBA 0.11.0 以上が必要）
.PHONY: run-ai
run-ai: build
	@echo "Running $(GAME_NAME) with the bridge to storyd..."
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
	@rm -f $(OUTPUT) $(ROUNDTRIP_OUTPUT)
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
	@echo "  make check    - Run tests and build the ROMs"
	@echo "  make storyd   - Start the helper program with Claude (needs ANTHROPIC_API_KEY)"
	@echo "  make storyd-fake - Start the helper program with a free fake AI"
	@echo "  make storyd-roundtrip - Start the helper program for run-roundtrip"
	@echo "  make run      - Build and run with mGBA emulator"
	@echo "  make run-ai   - Build and run with the bridge to storyd (mGBA 0.11.0+ and Lua)"
	@echo "  make run-roundtrip - Check the link to storyd (mGBA 0.11.0+ and Lua)"
	@echo "  make quick    - Quick build (no optimization)"
	@echo "  make clean    - Remove built files"
	@echo "  make size     - Show ROM size"
	@echo "  make help     - Show this help message"
