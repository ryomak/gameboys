# story

AI とつながる物語ゲームの土台です。
いまは、見本の文章を画面に表示しながら、ゲーム、mGBA、補助プログラム storyd の間で日本語の文章を往復させ、つながることを確かめます。

## 起動手順

必要なものは TinyGo、mGBA 0.11.0 以上、Go です。
TinyGo は Go の版に合うものを使います。Go 1.23 では TinyGo 0.41.1 で確かめました。0.42 以降は Go 1.25 以上が必要です。

1. storyd を起動する

   ```bash
   make -C story storyd
   ```

2. 別の端末で、ROM をビルドし、Lua を付けて mGBA を起動する

   ```bash
   make run-story
   ```

   `mgba-qt` も `mgba` もコマンドにない環境では、`make build-story` の後に、mGBA の実行ファイルへ
   `--script <bridge.lua の絶対パス> bin/story.gba` を渡します。

どちらが先でも構いません。Lua は約1秒おきにつなぎ直します。
storyd のポートを `-port` で変えるときは、`story/bridge/bridge.lua` の `PORT` も同じ値にします。

## 見本の文章

枠の中に見本の文章が出ます。A ボタンで次のページへ進み、最後のページの次は最初に戻ります。

| 1ページ目 | 2ページ目 |
|---|---|
| ![1ページ目](images/waiting.png) | ![2ページ目](images/waiting-2.png) |

## 枠の外側の色

往復確認の状態を表します。

| 青 | 緑 | 赤 |
|---|---|---|
| ![待っている](images/waiting.png) | ![成功](images/success.png) | ![失敗](images/failure.png) |
| 返事を待っている | 期待した文章が返ってきた | 違う文章か、壊れたデータが届いた |

ROM は成功するまで約3秒おきに送り直します。赤になっても、その後に正しい返事が届けば緑になります。

## 構成

```
ROM (main.go) ⇔ メモリ (mailbox) ⇔ Lua (bridge) ⇔ TCP 127.0.0.1:8765 ⇔ storyd (cmd/storyd)
```

| 場所 | 役割 |
|---|---|
| `protocol/` | 受け渡すデータの形式。分割されたデータの組み立てと破損の検出もここで行う |
| `mailbox/` | ROM 側のメモリ領域の読み書き |
| `bridge/bridge.lua` | メモリとソケットの間でバイト列をそのまま渡す |
| `roundtrip/` | 往復確認で返す文章の決まり |
| `engine/` | 物語の状態、選択、結末の判定。まだ ROM からは使っていない。規則は [`story-rules.md`](story-rules.md) |
| `builtin/` | ROM に入れる3つの物語。まだ ROM からは使っていない。作りは [`builtin-stories.md`](builtin-stories.md) |
| `cmd/storyd/` | 補助プログラム。127.0.0.1 だけで待ち受ける |

### データの形式

数値はリトルエンディアンです。本文は UTF-8 で、上限は 2048 バイトです。

| 位置 | 長さ | 内容 |
|---|---|---|
| 0 | 4 | 目印 `GBS1` |
| 4 | 4 | 番号。返事には元と同じ番号を付ける |
| 8 | 4 | 本文のバイト数 |
| 12 | 4 | 番号、バイト数、本文の CRC-32 |
| 16 | 可変 | 本文 |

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
