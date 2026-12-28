# story

舞台を選び、10場面の選択を重ねて結末にたどり着く物語ゲームです。
いまは ROM に入れた3つの物語で遊びます。AI の物語は、場面の出どころとして後から差し込みます。

## 起動手順

必要なものは TinyGo、mGBA、Go です。補助プログラムは要りません。
Go は `go.work` の指定で 1.25 が使われます。TinyGo は 1.25 に対応する 0.39 以上が必要で、0.39.0 で確かめました。
AI の物語を作る補助プログラムの使い方は [`ai-generation.md`](ai-generation.md) にあります。

```bash
make run-story
```

## 操作

| キー | 働き |
|---|---|
| START | タイトルから始める |
| 十字キーの上下 | 舞台と選択肢を選ぶ。両端で止まる |
| A | 決定、次のページへ |
| B | 前のページへ。選択肢の画面では、直前の文章に戻る |

どのキーも、押した瞬間に1回だけ働きます。押し続けても、文章や選択は飛びません。

## 画面の流れ

```
タイトル ─START→ 舞台の選択 ─A→ 本文 ─最後のページで A→ 選択肢 ─A→ 次の場面の本文
                                    ↑                     │
                                    └────────── B ────────┘
10場面目の選択 ─A→ 結末と、選んだ道のり ─最後のページで A→ タイトル
```

| タイトル | 舞台の選択 | 本文 |
|---|---|---|
| ![タイトル](images/title.png) | ![舞台の選択](images/stages.png) | ![本文](images/text.png) |

| 選択肢 | 読み返し | 結末 |
|---|---|---|
| ![選択肢](images/choices.png) | ![読み返し](images/review.png) | ![結末](images/ending.png) |

| 道のり | 道のりの続き |
|---|---|
| ![道のり](images/journey-1.png) | ![道のりの続き](images/journey-2.png) |

- 読み返しは本文の最後のページから始まる。A で進むと選択肢に戻り、選択位置も物語の状態も変わらない
- 結末の名前は、結末のどのページでも見出しに出る
- 場面の本文と選択肢には、場面に合う背景が付く。一覧と作り方は [`backgrounds.md`](backgrounds.md)
- タイトルに戻ると、状態はすべて消える

画面の状態と移り変わりは `play/` にあり、描画に依存しません。`main.go` がキーを渡し、`draw.go` が `play.View` を描きます。
描くのは状態が変わったときだけです。裏の面に描き終えてから、VBlank で切り替えます。

## 往復確認

ゲーム、mGBA、storyd の間で日本語の文章を往復させ、つながることを確かめる専用の ROM です。ゲームには入っていません。
mGBA は 0.11.0 以上が必要です。

1. storyd を起動する

   ```bash
   make -C story storyd-roundtrip
   ```

2. 別の端末で、ROM をビルドし、Lua を付けて mGBA を起動する

   ```bash
   make -C story run-roundtrip
   ```

   `mgba-qt` も `mgba` もコマンドにない環境では、`make -C story build-roundtrip` の後に、mGBA の実行ファイルへ
   `--script <bridge.lua の絶対パス> bin/story-roundtrip.gba` を渡します。

どちらが先でも構いません。Lua は約1秒おきにつなぎ直します。
storyd のポートを `-port` で変えるときは、`story/bridge/bridge.lua` の `PORT` も同じ値にします。

### 見本の文章

枠の中に見本の文章が出ます。A ボタンで次のページへ進み、最後のページの次は最初に戻ります。

| 1ページ目 | 2ページ目 |
|---|---|
| ![1ページ目](images/waiting.png) | ![2ページ目](images/waiting-2.png) |

### 枠の外側の色

往復確認の状態を表します。

| 青 | 緑 | 赤 |
|---|---|---|
| ![待っている](images/waiting.png) | ![成功](images/success.png) | ![失敗](images/failure.png) |
| 返事を待っている | 期待した文章が返ってきた | 違う文章か、壊れたデータが届いた |

ROM は成功するまで約3秒おきに送り直します。赤になっても、その後に正しい返事が届けば緑になります。

## 構成

```
往復確認の ROM (cmd/roundtrip) ⇔ メモリ (mailbox) ⇔ Lua (bridge) ⇔ TCP 127.0.0.1:8765 ⇔ storyd (cmd/storyd)
```

| 場所 | 役割 |
|---|---|
| `main.go`、`draw.go` | キー入力と描画 |
| `play/` | タイトルから結末までの画面の移り変わり |
| `target/` | スタックの配置を直した TinyGo のビルド設定 |
| `cmd/roundtrip/` | 往復確認の ROM |
| `protocol/` | 受け渡すデータの形式。分割されたデータの組み立てと破損の検出もここで行う |
| `message/` | 場面の依頼と応答の内容、上限、検証。形式は [`messages.md`](messages.md) |
| `mailbox/` | ROM 側のメモリ領域の読み書き |
| `bridge/bridge.lua` | メモリとソケットの間でバイト列をそのまま渡す |
| `roundtrip/` | 往復確認で返す文章の決まり |
| `engine/` | 物語の状態、選択、結末の判定。規則は [`story-rules.md`](story-rules.md) |
| `builtin/` | ROM に入れる3つの物語。作りは [`builtin-stories.md`](builtin-stories.md) |
| `background/` | 背景の番号、一覧、ROM 用の絵 |
| `cmd/backgrounds/` | 背景を描き、ROM 用のデータに変換する道具 |
| `cmd/storyd/` | 補助プログラム。127.0.0.1 だけで待ち受け、Claude API で物語を作る。使い方は [`ai-generation.md`](ai-generation.md) |

### スタックの配置

TinyGo 0.39.0 の `gameboy-advance` は、IWRAM の先頭から 1KB の所にスタックの始まりを置きます。1KB を超えると IWRAM の手前にあふれ、EWRAM の末尾にある GC の管理表を壊します。
このゲームは最大で約 2.4KB を使い（6周した実測）、元の設定では3周目の途中で止まりました。`target/story.json` では 16KB を確保しています。
`tinygo build` を直接使うときは、`story/` で `-target=target/story.json` を付けます。

### データの形式

数値はリトルエンディアンです。本文は UTF-8 で、上限は 2048 バイトです。

| 位置 | 長さ | 内容 |
|---|---|---|
| 0 | 4 | 目印 `GBS1` |
| 4 | 4 | 番号。返事には元と同じ番号を付ける |
| 8 | 4 | 本文のバイト数 |
| 12 | 4 | 番号、バイト数、本文の CRC-32 |
| 16 | 可変 | 本文 |

場面の依頼と応答では、本文に [`messages.md`](messages.md) の内容を入れます。

### メモリ領域

| 位置 | 長さ | 内容 |
|---|---|---|
| 0 | 16 | 目印 `GBSTORY-MAILBOX1` |
| 16 | 4 | この領域の番地 |
| 20 | 4 | 送信用、受信用それぞれの大きさ（2064） |
| 24 | 4 | 送信用に入っているバイト数。0 は空 |
| 28 | 4 | 受信用に入っているバイト数。0 は空 |
| 32 | 2064 | 送信用（ROM → Lua） |
| 2096 | 2064 | 受信用（Lua → ROM） |

書く側は中身を書いてからバイト数を書き、読む側は読み終えたらバイト数を 0 に戻します。
場所の見つけ方は [`docs/mgba-scripting.md`](../../docs/mgba-scripting.md) にあります。

## テスト

```bash
make -C story test    # go vet と go test
make -C story check   # テストと ROM のビルド
```
