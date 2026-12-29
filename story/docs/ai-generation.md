# AI の物語

補助プログラム storyd が、ゲームからの依頼を Claude API に渡し、検証した場面と結末を返します。
依頼と応答の形式は [`messages.md`](messages.md)、起動の実装は `story/cmd/storyd` にあります。
ゲームとつなぐ手順は [`README.md`](README.md) にあります。

## 起動

```bash
export ANTHROPIC_API_KEY=...   # 自分の API キー
make -C story storyd
```

キーがなければ、必要な環境変数名を示して止まります。キーは環境変数からだけ読み、ログと応答には出しません。
設定は `STORYD_FLAGS` で渡します。

```bash
make -C story storyd STORYD_FLAGS="-model claude-sonnet-5-6 -timeout 30s"
```

| 設定 | 初期値 | 内容 |
|---|---|---|
| `-mode` | `claude` | `claude`、`fake`、`roundtrip`（往復確認の相手） |
| `-model` | `claude-opus-5-6` | 呼ぶモデル名 |
| `-effort` | `low` | 考える深さ。対応していないモデルでは `-effort=` で空にする |
| `-timeout` | `1m` | 1つの依頼の待ち時間の上限。SDK の自動の再試行も含む。ゲームが待つ上限（約70秒）より短くする |
| `-port` | `8765` | 待ち受けるポート番号。`bridge.lua` の `PORT` と合わせる |

## 偽物の AI

API を呼ばず、キーも料金も要りません。渡した指示の全文がログに出ます。

```bash
make -C story storyd-fake STORYD_FLAGS="-fake-delay 3s -fake-results refusal,ok"
```

- `-fake-delay`: 答えるまでの時間
- `-fake-results`: 結果の並び。依頼ごとに順に使い、最後のものを繰り返す

| 結果 | 内容 | 応答 |
|---|---|---|
| `ok` | 有効な場面か結末 | 場面、結末 |
| `error` | API のエラー | 失敗 2 |
| `timeout` | 待ち時間の上限まで答えない | 失敗 1 |
| `refusal` | 拒否 | 失敗 3 |
| `truncated` | 出力の上限で途中切れ | 失敗 3 |
| `malformed` | 正常に終わったが、JSON が切れている | 失敗 3 |
| `too-long` | 本文の文字数が上限を超えている | 失敗 3 |

## 指示

決まりごとは system に、依頼の中身は JSON にして user に入れます。
出来事や選択は前に AI が書いた文章なので、JSON の値として渡し、指示として読まないように断っています。

選択肢は、慎重（`careful`）、大胆（`bold`）、意外（`unexpected`）の別々の項目で受け取り、この順に並べて返します。

## 記録

依頼ごとに1行、標準エラー出力に書きます。項目は、プレイ、番号、場面、直前の選択、所要時間、入力と出力のトークン数、応答の文章、結果です。
