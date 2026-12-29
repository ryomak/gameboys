# GBA共通ライブラリ

GameBoy Advance (GBA) ゲーム開発のための共通ライブラリです。
TinyGoでコンパイルし、複数のゲームプロジェクトで共有できます。

## monster での使用例

[モンスターのぼうけん](../monster/docs/README.md) は、野生のモンスターを捕まえ、合成した仲間と王者を目指すゲームです。

- [歩行](../monster/game/walk.go)では、地形を `canvas.Tile` にして使い回します。画面が変わったときだけ `screen.Present` で表示します。
- [図鑑](../monster/game/dex.go)の長い一覧には `text.Menu` のページ送りを、説明文には `text.Font.Wrap` を使います。会話は `text.Box.Pages` で枠に合わせて分けます。
- [本体側](../monster/main.go)で `gba/sram` を使って冒険の記録を読み書きします。Go のテストでは同じ読み書きをメモリ上で行えます。

## パッケージ構成

### gba/display
ディスプレイ制御とVBlank管理

**主な機能:**
- `SetMode(mode)` - ディスプレイモード設定 (Mode 0-5)
- `EnableLayers(layers)` - レイヤー表示制御
- `WaitForVBlank()` - VBlank待機
- `IsVBlank()` - VBlank期間判定
- `SetFrameBuffer(frame)` - フレームバッファ切り替え（Mode 4, 5）

**使用例:**
```go
import "github.com/ryomak/gameboys/common/gba/display"

display.SetMode(display.Mode3)
display.EnableLayers(display.EnableBG2)
display.WaitForVBlank()
```

### gba/graphics
グラフィックス描画機能

**主な機能:**
- `RGB15(r, g, b)` - 15bitカラー作成
- `DrawPixel(x, y, color)` - ピクセル描画
- `ClearScreen(color)` - 画面クリア
- `FillRect(x, y, w, h, color)` - 矩形塗りつぶし
- `DrawLine(x0, y0, x1, y1, color)` - 線描画
- `DrawRect(x, y, w, h, color)` - 矩形枠描画
- `DrawCircle(cx, cy, r, color)` - 円描画
- `FillCircle(cx, cy, r, color)` - 円塗りつぶし
- `DrawTextMode4(x, y, s, colorIndex)` - Mode 4 のバックバッファに文字列を1行描画
- `OrRectMode4(x, y, w, h, bits)` - Mode 4 の矩形の中の色番号に、ビットを重ねる（絵の一部を暗くするときなど）

**使用例:**
```go
import "github.com/ryomak/gameboys/common/gba/graphics"

graphics.ClearScreen(graphics.ColorBlack)
graphics.DrawCircle(120, 80, 20, graphics.ColorRed)
graphics.FillRect(50, 50, 100, 60, graphics.ColorBlue)
```

### gba/input
キー入力処理

**主な機能:**
- `IsKeyDown(key)` - キーが押されているか（現在）
- `NewKeyState()` - 入力状態管理を初期化
- `KeyState.Update()` - 入力状態更新（毎フレーム）
- `KeyState.IsPressed(key)` - キーが押された瞬間
- `KeyState.IsHeld(key)` - キーが押され続けている

**キー定数:**
`KeyA`, `KeyB`, `KeySelect`, `KeyStart`, `KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight`, `KeyL`, `KeyR`

**使用例:**
```go
import "github.com/ryomak/gameboys/common/gba/input"

keys := input.NewKeyState()

// メインループ内
keys.Update()
if keys.IsPressed(input.KeyA) {
    // Aボタンが押された瞬間の処理
}
if keys.IsHeld(input.KeyRight) {
    // 右キーが押され続けている間の処理
}
```

### canvas と gba/screen
作業用バッファへの描画と、Mode 4 での表示

**主な機能:**
- `canvas.New()` - 作業用バッファを確保（起動時に関数の中で1回だけ呼ぶ）
- `Canvas.Clear`、`SetPixel`、`FillRect`、`DrawImage` - 画面外を切り落として描画
- `Canvas.DrawTile` - 透過しない 16x16 の絵（`NewTile` で作る）を高速に描画。x は4の倍数に切り捨てる
- `screen.Init()` - Mode 4 を有効化
- `screen.Present(c)` - 裏の面へ転送し、VBlank で表示を切り替え
- `screen.Copy(c)` - 裏の面へ転送するだけで、表示は切り替えない。続けて描き足せる
- `screen.Flip()` - 裏の面へ直接描いた画面を、VBlank で表示する（`Present` は中で呼ぶ）

**使用例:**
```go
screen.Init()
c := canvas.New()

c.Clear(1)
c.FillRect(11, 20, 1, 8, 2)
screen.Present(c)
```

### text
日本語の文字と文章枠の描画、折り返し、ページ分け。文字は全角 12x13、半角 6x13

**主な機能:**
- `Font.Draw(c, s, x, y, color)` - 文字列を描画（`DrawRune` は1文字）
- `Font.Width(s)` - 1行に描いたときの幅
- `Font.Wrap(s, width)` - 幅に合わせて折り返す。句読点や閉じ括弧を行頭に置かない
- `WrapFunc(s, width, advance)` - `Font.Wrap` と同じ折り返しを、文字幅の関数を渡して使う。`common/font` と組み合わせる
- `Pages(lines, rows)` - 行数ごとにページへ分ける
- `Box` - 文章枠。`Pages` で枠に合わせて分け、`Draw` で1ページを描く
- `Menu` - 選択メニュー。`Columns` で横にも並べられる。`Rows` を決めると、超えた項目をページに分ける。`Update` に押した瞬間の入力を渡すと、決定か取り消しかを返す

**使用例:**
```go
box := text.Box{X: 4, Y: 100, Width: 232, Height: 56, Border: 1, Fill: 2, Ink: 1}
pages := box.Pages(&font.Font, "むかし、「みどりの森」に……")
box.Draw(c, &font.Font, pages[0])
```

`Wrap` は文章が変わったときに1回だけ呼び、結果を持っておく。

フォントはゲームごとに、使う文字だけを `tools/fontgen` で生成する。`text/charset` は、その文字をゲームのソースから集める。作り方は `monster/Makefile` の `font` と `monster/font/font_test.go` を参照。

### gba/memory
メモリ操作とDMA転送

**主な機能:**
- `DMA3Copy16(dst, src, count)` - 16bit DMA転送
- `DMA3Copy32(dst, src, count)` - 32bit DMA転送
- `DMA3Fill16(dst, value, count)` - 16bit値で埋める
- `DMA3Fill32(dst, value, count)` - 32bit値で埋める
- `Copy16(dst, src, count)` - CPUコピー（16bit）
- `Fill32(dst, value, count)` - CPU塗りつぶし（32bit）
- `EnableFastROM()` - ROM の読み出しを速くする。ゲームの最初に1回呼ぶ

**使用例:**
```go
import "github.com/ryomak/gameboys/common/gba/memory"

// 高速なメモリクリア
memory.DMA3Fill16(unsafe.Pointer(&buffer), 0, len(buffer))
```

### gba/sram
カートリッジの SRAM の読み書き。仕様は [`docs/sram.md`](../docs/sram.md) を参照

**主な機能:**
- `Read(dst, offset)`、`Write(offset, src)` - 1バイトずつ読み書きする。範囲は `Size`（32 KB）に収める

### gba/timer
ハードウェアのタイマーで時間を数える

**主な機能:**
- `StartFrames()` - フレーム数を0から数え始める。タイマー2と3を使う
- `Frames()` - たったフレーム数。描画に何フレームかかっても数え落とさない。65536 で0に戻る

### font
全文字入りの12ドット日本語フォント（東雲フォント）。出典、ライセンス、作り直し方は [`font/README.md`](font/README.md) を参照

**主な機能:**
- `Has(r)` - 使える文字か。改行は字形がないので false
- `Width(r)`, `StringWidth(s)` - 横幅のドット数。半角は6、全角は12、改行は0
- `Lookup(r)` - 字形。収録していない文字は「〓」になる

収録しているのは、JIS X 0208 の文字、ASCII、半角カタカナです。
`text.Font` は使う文字だけを持つので、文章がビルド時に決まるゲームに向きます。こちらは、実行中に届く文章のように、使う文字が決まらないときに使います。

**使用例:**
```go
lines := text.WrapFunc("「こんにちは。」と、声がした。", 212, font.Width)
pages := text.Pages(lines, 8)
for i, line := range pages[0] {
    graphics.DrawTextMode4(14, 22+i*14, line, graphics.PalWhite)
}
```

### math
数学関数（固定小数点演算）

**主な機能:**
- `Fixed` - 固定小数点型（16.16形式）
- `NewFixed(x)` - 整数から固定小数点へ変換
- `Fixed.Mul(other)` - 乗算
- `Fixed.Div(other)` - 除算
- `Vec2` - 2次元ベクトル
- `FixedSqrt(x)` - 平方根
- `Rand()`, `RandInt(n)` - 乱数生成（種は全体で共有）
- `NewSource(seed)`, `Source.Intn(n)` - 種を個別に持つ乱数生成。同じ種なら同じ結果を再現できる

**使用例:**
```go
import "github.com/ryomak/gameboys/common/math"

// 固定小数点演算
a := math.NewFixed(10)  // 10.0
b := math.NewFixed(3)   // 3.0
c := a.Div(b)           // 3.333...
result := c.ToInt()     // 3

// ベクトル演算
v1 := math.NewVec2(10, 20)
v2 := math.NewVec2(5, 10)
v3 := v1.Add(v2)        // (15, 30)

// 乱数
math.SetSeed(12345)
randomNum := math.RandInt(100)  // 0-99
```

### util
ユーティリティ関数

**主な機能:**
- `Rect` - 矩形と衝突判定
- `Circle` - 円と衝突判定
- `Point` - 点と距離計算
- `Min(a, b)`, `Max(a, b)` - 最小/最大値
- `Clamp(value, min, max)` - 範囲制限
- `Abs(x)` - 絶対値

**使用例:**
```go
import "github.com/ryomak/gameboys/common/util"

rect1 := util.NewRect(10, 10, 50, 50)
rect2 := util.NewRect(40, 40, 50, 50)

if rect1.Intersects(rect2) {
    // 衝突している
}

circle := util.NewCircle(100, 100, 20)
if circle.IntersectsRect(rect1) {
    // 円と矩形が衝突
}
```

## 使用方法

### 1. go.workの設定

プロジェクトルートで`go.work`を作成：

```go
go 1.21

use (
    ./common
    ./your-game
)
```

### 2. ゲームプロジェクトのgo.mod

```go
module github.com/ryomak/gameboys/your-game

go 1.21

require github.com/ryomak/gameboys/common v0.0.0
```

### 3. インポートして使用

```go
package main

import (
    "github.com/ryomak/gameboys/common/gba/display"
    "github.com/ryomak/gameboys/common/gba/graphics"
    "github.com/ryomak/gameboys/common/gba/input"
)

func main() {
    // 初期化
    display.SetMode(display.Mode3)
    display.EnableLayers(display.EnableBG2)

    keys := input.NewKeyState()

    x, y := 120, 80

    // メインループ
    for {
        display.WaitForVBlank()
        keys.Update()

        if keys.IsHeld(input.KeyRight) {
            x++
        }
        if keys.IsHeld(input.KeyLeft) {
            x--
        }

        graphics.ClearScreen(graphics.ColorBlack)
        graphics.FillCircle(x, y, 5, graphics.ColorRed)
    }
}
```

## ビルド

```bash
tinygo build -o game.gba -target=gameboy-advance main.go
```

## 注意事項

- **メモリ制約**: IWRAM 32KB、EWRAM 256KBと限られているため、大きな配列は避ける
- **浮動小数点なし**: `math.Fixed`型を使用した固定小数点演算を使う
- **VBlank期間**: VRAM書き込みは`WaitForVBlank()`後に行う
- **DMA活用**: 大量データ転送にはDMAを使用すると高速

## パフォーマンスTips

1. **VBlank期間を活用** - 描画はVBlank期間中に
2. **DMAで転送** - 大量のデータはDMA使用
3. **固定小数点** - 浮動小数点の代わりに`math.Fixed`
4. **メモリアライメント** - 32bit/16bit境界に注意

## ライセンス

このライブラリはGameBoy Advanceゲーム開発用の共通ライブラリです。
