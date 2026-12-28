# mGBA のスクリプト

ROM のメモリと PC のプログラムを Lua でつなぐために調べた、mGBA のスクリプト仕様と実測結果です。
使い方は [`story/docs/README.md`](../story/docs/README.md) にあります。

## 使う機能

| 機能 | 動き |
|---|---|
| `callbacks:add("frame", f)` | 1フレーム終わるたびに `f` を呼ぶ |
| `emu:readRange(address, length)` | メモリをバイト列で読む。途中の 0 も保たれる |
| `emu:read32` / `write8` / `write32` | 1つの値を読み書きする |
| `socket.tcp()`、`sock:connect(host, port)` | 接続する。成否が決まるまで mGBA が止まる |
| `sock:hasdata()` | 読めるものがあれば真 |
| `sock:receive(maxBytes)` | 届いている分だけ返す。1件の途中で切れることがある |
| `sock:send(data)` | 送れたバイト数を返す |

`emu` はゲームを読み込んだ後だけ使えます。`callbacks` と `socket` はいつでも使えます。

### 文書だけでは分からない動き

mGBA 0.11.0 のソース（`src/script/socket.c`、`src/script/engines/lua.c`）で確かめました。

- 接続後のソケットは待たない設定になる。待つのは `connect` だけ
- 相手が切断すると、`hasdata()` が真になり、続く `receive()` が `nil, エラー` を返す
- `send()` は一部しか送れないことがある。残りは次のフレームで送る
- 送信バッファが一杯のときは `nil, socket.ERRORS.AGAIN` が返る。切断ではない

## スクリプトの読み込み方

- 0.11.0: `mGBA --script bridge.lua game.gba`
- 0.10 系: `--script` はない。Tools メニューの Scripting… から読み込む

0.11.0 の公式配布版は Lua 5.4 で動きます。

## メモリの場所の見つけ方

TinyGo の配置（`targets/gameboy-advance.ld`）は次のとおりです。

- EWRAM（`0x02000000` から 256KB）は全体がヒープ。固定番地に書くと、ゲームのデータを壊す
- 大域変数は IWRAM（`0x03000000` から）に置かれ、リンカが場所を確保する

そこで受け渡し領域を大域変数にし、先頭に16バイトの目印と自分の番地を書きます。
Lua は IWRAM から目印を探し、書かれた番地が見つけた番地と一致したものだけを使います。
目印の写しがメモリのどこかにあっても、番地が合わないので間違えません。
ビルドで場所が変わっても、Lua を直す必要はありません。

## 実測結果

2026-12-26、macOS（Apple Silicon）、mGBA 0.11.0 公式配布版、TinyGo 0.41.1、Go 1.23.12 で測りました。

| 試したこと | 結果 |
|---|---|
| storyd より先に mGBA を起動し、約7秒後に storyd を起動 | 自動でつながり、往復に成功 |
| 接続先がない間のフレーム数 | 毎秒 58〜61。止まらない |
| 返事を1バイトずつ、4ミリ秒おきに送る | 復元できた |
| 返事の途中で接続を切る | つなぎ直して再送し、成功。古い断片を捨てる間だけ失敗の色が出る |
| 1回目の返事を壊す | 失敗の色になり、再送後に成功 |
| 違う文章を返す | 失敗の色のまま |
| 動作中にゲームをリセット | 領域を見つけ直し、往復に成功 |
| 返事を本文の上限近くまで長くする | 往復に成功 |

storyd のログ:

```
storyd: 2026/12/26 00:12:39 待ち受け中: 127.0.0.1:8765
storyd: 2026/12/26 00:12:39 接続: 127.0.0.1:56367
storyd: 2026/12/26 00:12:39 受信 番号=1: "こんにちは。ゲームボーイアドバンスから、物語の世界へ。"
storyd: 2026/12/26 00:12:39 返信 番号=1: "こんにちは。ゲームボーイアドバンスから、物語の世界へ。、と storyd が受け取りました。"
```

mGBA 0.10 系と、macOS 以外では試していません。

## 参考資料

- [mGBA Scripting API](https://mgba.io/docs/scripting.html)
- [TinyGo のメモリ配置](https://raw.githubusercontent.com/tinygo-org/tinygo/release/targets/gameboy-advance.ld)
