# GameBoy Advance Games in Go

Go言語（TinyGo）で作るGameBoy Advance（GBA）ゲーム開発プロジェクトです。

## プロジェクト概要

このプロジェクトは、TinyGoを使ってGBA向けのゲームを開発するためのフレームワークとサンプルゲーム集です。
共通ライブラリを作成し、複数のゲームで再利用できる構造になっています。

## ディレクトリ構成

```
.
├── README.md             # このファイル
├── CLAUDE.md             # プロジェクト方針
├── go.work               # Goワークスペース設定
├── Makefile              # ルートMakefile
├── docs/                 # GBA開発ドキュメント
│   ├── README.md        # ドキュメント概要
│   ├── hardware-spec.md # GBAハードウェア仕様
│   ├── memory-map.md    # メモリマップとI/Oレジスタ
│   ├── tinygo-implementation.md  # TinyGo実装方針
│   ├── common-design.md # 共通ライブラリ設計
│   ├── mode4-work-buffer.md # Mode 4 と作業用バッファ
│   └── mgba-scripting.md # mGBAのスクリプト仕様と実測結果
├── bin/                  # ビルド成果物（.gbaファイル）
├── common/               # 共通ライブラリ
│   ├── go.mod
│   ├── README.md
│   ├── canvas/          # 作業用バッファと描画（ハードウェア非依存）
│   ├── gba/             # GBA固有機能
│   │   ├── display/    # ディスプレイ制御
│   │   ├── graphics/   # グラフィックス描画
│   │   ├── input/      # キー入力
│   │   ├── memory/     # メモリ操作・DMA
│   │   ├── screen/     # 作業用バッファの表示（Mode 4）
│   │   └── sram/       # SRAM の読み書き
│   ├── font/            # 全文字入りの日本語フォント（東雲）と出典
│   ├── cmd/fontgen/     # common/font のデータを作る道具
│   ├── math/            # 数学関数（固定小数点演算）
│   ├── text/            # 日本語の文字と文章枠、折り返し、選択メニュー（ハードウェア非依存）
│   └── util/            # ユーティリティ（衝突判定など）
├── tools/artpreview/     # monster の画面と絵を PNG に書き出す道具
├── tools/fontgen/        # フォントを Go のソースに変換する道具と、フォントの原本
├── demo/                 # デモゲーム
│   ├── main.go
│   ├── go.mod
│   ├── Makefile
│   └── docs/
│       └── README.md    # ゲーム仕様
├── monster/              # モンスターゲーム
│   ├── main.go          # ハードウェアとの接続
│   ├── game/            # 状態の更新と描画
│   ├── battle/          # モンスターと技のデータ、戦闘の計算
│   ├── field/           # マップ、移動、出会いの判定
│   ├── fusion/          # 合成の規則と記録
│   ├── save/            # セーブ用のバイト列への変換と復元
│   ├── font/            # 使う文字だけのフォント（make font で生成）
│   ├── target/          # TinyGoのビルド設定（スタックの配置）
│   ├── go.mod
│   ├── Makefile
│   └── docs/
│       └── README.md    # ゲーム仕様
└── story/                # 物語ゲーム
    ├── main.go          # ハードウェアとの接続
    ├── draw.go          # 描画
    ├── play/            # 画面の移り変わり
    ├── remote/          # 補助プログラムへの依頼と応答の照合
    ├── target/          # TinyGoのビルド設定（スタックの配置）
    ├── go.mod
    ├── Makefile
    ├── protocol/        # 受け渡すデータの形式
    ├── mailbox/         # ROM側の受け渡し領域
    ├── roundtrip/       # 往復確認で返す文章の決まり
    ├── engine/          # 物語の状態、選択、結末の判定
    ├── builtin/         # ROMに入れる3つの物語
    ├── background/      # 背景の一覧とROM用の絵
    ├── bridge/          # mGBAで動かすLua
    ├── cmd/storyd/      # PC側の補助プログラム
    ├── cmd/storywait/   # 選択後の待ち時間の計測
    ├── cmd/roundtrip/   # storydとの往復確認のROM
    ├── cmd/backgrounds/ # 背景を描き、ROM用のデータに変換する道具
    └── docs/
        ├── README.md    # 操作、画面の流れ、構成
        ├── story-rules.md # 物語の規則
        ├── ai-generation.md # 補助プログラムとAIの物語
        ├── builtin-stories.md # 内蔵の物語の作り
        └── backgrounds.md # 背景の一覧と作り方

```

## 必要な環境

### 必須

- **Go** 1.26.12（Go 1.21 以上で `GOTOOLCHAIN=auto` の場合、`go.work` の指定に従って必要に応じて自動取得）
- **TinyGo** 0.45.0 でビルド確認済み。この版は Go 1.26 または 1.27 が必要です。

### 推奨

- **mGBA**: GBAエミュレータ（テスト用）

### インストール方法

```bash
# macOS
brew install go
brew tap tinygo-org/tools
brew trust tinygo-org/tools
brew install tinygo
brew install mgba   # story の AI の物語には 0.11.0 以上が必要。story/docs/README.md を参照

# Linux (Ubuntu/Debian)
# Go: https://golang.org/dl/
# TinyGo: https://tinygo.org/getting-started/install/
# mGBA: https://mgba.io/downloads.html
```

## クイックスタート

### 1. 環境確認

```bash
make check-env
```

### 2. デモゲームをビルド

```bash
make build-demo
```

ビルドが成功すると `bin/demo.gba` が生成されます。

### 3. デモゲームを実行

```bash
make run-demo
```

mGBAエミュレータでゲームが起動します。

## 使い方

### 全ゲームをビルド

```bash
make build-all
# または単に
make
```

### 特定のゲームをビルド

```bash
make build-demo
```

### 特定のゲームを実行

```bash
make run-demo
```

### ビルドファイルをクリーン

```bash
make clean
```

### ビルド済みROM一覧

```bash
make list
```

### その他のコマンド

```bash
make help  # ヘルプ表示
```

## ゲーム一覧

### demo
ボール移動デモゲーム。共通ライブラリの使い方を示すサンプルです。

**操作方法:**
- 十字キー: ボール移動
- Aボタン: ボールの色変更
- Bボタン: 星の色変更
- Start + Select: 終了

詳細は [`demo/docs/README.md`](demo/docs/README.md) を参照。

### monster

`make run-monster` で「モンスターのぼうけん」を起動します。相棒を1匹選び、町、草原、森、洞窟を歩き、野生のモンスターと戦って捕まえ、町で回復、買い物、預け入れ、合成ができます。各エリアのライバルに勝つと次のエリアへ進め、3人に勝つと王者に挑めます。

王者に勝ち、エンディングの最後で START を押すと、第二部で町の西の星の塔に入れます。3人との再戦に勝つと、塔の奥でヨミに挑めます。START のメニューからセーブし、タイトルの「つづきから」で再開できます。

**操作方法:**
- A または START: タイトルから始める
- 十字キー: 1マスずつ移動、メニューの選択
- START: 歩いているときに手持ち、道具、図鑑、セーブのメニューを開く
- A: 決定、向いている先を調べる
- B: 取り消し

最初は町の東から草原へ。草むらで野生に出会ったら、HP を減らしてから「捕まえる」を選ぶと成功しやすくなります。相棒と合わせて3匹になったら、町の星の看板で合成を試せます。

[遊び方と戦闘のルール](monster/docs/README.md) · [エンディングまでの画面と記録](monster/docs/playtest.md) · [M+ BITMAP FONTS の出典とライセンス](tools/fontgen/mplus/README.md)

### story
舞台を選び、10場面の選択を重ねて結末にたどり着く物語ゲーム。3つの物語が入っています。PCの補助プログラムにつなぐと、AIが物語を作ります。

**操作方法:**
- START: タイトルから始める
- 十字キーの上下: 選択
- A: 決定、次のページへ
- B: 前のページへ（選択肢の画面では、直前の文章の読み返し）

内蔵の物語は `make run-story` で遊べます。AIの物語で遊ぶ手順は [`story/docs/README.md`](story/docs/README.md#起動手順) を参照。

## 共通ライブラリ

`common/` ディレクトリには、GBAゲーム開発のための共通機能が実装されています。

### 主要パッケージ

- **canvas**: 作業用バッファへの描画（画素、矩形、透過色つきの絵）
- **gba/display**: ディスプレイ制御、VBlank管理
- **gba/graphics**: 描画機能（ピクセル、図形、色変換）
- **gba/input**: キー入力処理
- **gba/memory**: DMA転送、メモリ操作
- **gba/screen**: 作業用バッファの表示（Mode 4）
- **gba/sram**: カートリッジの SRAM の読み書き
- **gba/timer**: タイマーでフレーム数を数える
- **font**: 全文字入りの12ドット日本語フォント（東雲フォント）
- **math**: 固定小数点演算、ベクトル、乱数
- **text**: 日本語の文字と文章枠の描画、折り返し、ページ分け、選択メニュー
- **util**: 衝突判定、ユーティリティ関数

詳細は [`common/README.md`](common/README.md) を参照。

## 新しいゲームの作り方

### 1. ゲームディレクトリを作成

```bash
mkdir your-game
mkdir your-game/docs
```

### 2. go.modを作成

```go
module github.com/ryomak/gameboys/your-game

go 1.21

require github.com/ryomak/gameboys/common v0.0.0

replace github.com/ryomak/gameboys/common => ../common
```

### 3. main.goを作成

```go
package main

import (
    "github.com/ryomak/gameboys/common/gba/display"
    "github.com/ryomak/gameboys/common/gba/graphics"
    "github.com/ryomak/gameboys/common/gba/input"
)

func main() {
    display.SetMode(display.Mode3)
    display.EnableLayers(display.EnableBG2)
    keys := input.NewKeyState()

    for {
        display.WaitForVBlank()
        keys.Update()

        graphics.ClearScreen(graphics.ColorBlack)
        // ゲームロジックをここに書く
    }
}
```

### 4. Makefileを作成

`demo/Makefile` をコピーして、`GAME_NAME` を変更。

### 5. go.workに追加

```go
use (
    ./common
    ./demo
    ./your-game  // 追加
)
```

### 6. ルートMakefileに追加

```makefile
GAMES = demo your-game
```

## ドキュメント

詳細なドキュメントは `docs/` ディレクトリにあります：

- **[hardware-spec.md](docs/hardware-spec.md)**: GBAのハードウェア仕様
- **[memory-map.md](docs/memory-map.md)**: メモリマップとI/Oレジスタ
- **[tinygo-implementation.md](docs/tinygo-implementation.md)**: TinyGoでの実装方針
- **[common-design.md](docs/common-design.md)**: 共通ライブラリの設計
- **[mode4-work-buffer.md](docs/mode4-work-buffer.md)**: Mode 4 の書き込み単位と作業用バッファ
- **[mgba-scripting.md](docs/mgba-scripting.md)**: mGBA のスクリプト仕様と実測結果
- **[sram.md](docs/sram.md)**: SRAM へのセーブの仕様と、読み書きの決まり

## ビルド方法

### 基本的なビルド

```bash
cd your-game
tinygo build -o ../bin/your-game.gba -target=gameboy-advance main.go
```

### 最適化ビルド

```bash
tinygo build -o game.gba -target=gameboy-advance -opt=z main.go
```

### 実行

```bash
mgba-qt game.gba
```

## パフォーマンスTips

1. **VBlank期間を活用**: VRAM書き込みはVBlank期間中に
2. **DMAを使用**: 大量データ転送はDMAで高速化
3. **固定小数点演算**: `math.Fixed`を使用（浮動小数点なし）
4. **メモリ制約**: IWRAM 32KB、EWRAM 256KBに注意

## 制約事項

### TinyGoの制約
- リフレクション機能が制限される
- 一部の標準ライブラリが使用不可
- `fmt`パッケージは重い（非推奨）

### GBAの制約
- メモリが限られる（IWRAM 32KB、EWRAM 256KB）
- 浮動小数点演算のハードウェアサポートなし
- ファイルシステムなし

## トラブルシューティング

### TinyGoのビルドエラー

```bash
# TinyGoのバージョン確認
tinygo version

# GBAターゲットがサポートされているか確認
tinygo targets | grep gameboy
```

### エミュレータが起動しない

```bash
# mGBAがインストールされているか確認
which mgba-qt
which mgba

# 手動で起動
mgba-qt bin/demo.gba
```

### 共通ライブラリが見つからない

```bash
# Goワークスペースを同期
go work sync

# または環境確認
make check-env
```

## 参考資料

- [TinyGo公式ドキュメント](https://tinygo.org/docs/)
- [TinyGo GBA Support](https://tinygo.org/docs/reference/microcontrollers/gameboy-advance/)
- [Tonc: GBA Programming](https://www.coranac.com/tonc/text/)
- [GBATEK](http://problemkaputt.de/gbatek.htm)
- [awesome-gbadev](https://github.com/gbadev-org/awesome-gbadev)

## ライセンス

このプロジェクトはGameBoy Advanceゲーム開発の学習・研究用です。

文字は M+ BITMAP FONTS（Copyright 2002-2005 COZ）を使っています。出典とライセンスは [`tools/fontgen/mplus/README.md`](tools/fontgen/mplus/README.md) にあります。

## 貢献

新しいゲームや共通ライブラリの改善は歓迎します！
