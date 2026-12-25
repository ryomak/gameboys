# 日本語フォント

東雲フォントの12ドット（ゴシック体）を、ROM に置くデータへ変換したものです。

## 出典とライセンス

| 項目 | 内容 |
|---|---|
| 名前 | 東雲フォントファミリー（Shinonome font family）0.9.11 |
| 配布元 | http://openlab.ring.gr.jp/efont/shinonome/ |
| 配布物 | http://openlab.ring.gr.jp/efont/dist/shinonome/shinonome-0.9.11p1.tar.bz2 |
| 配布物の SHA-256 | `95663c95c92ba5765f63ccbdf033eb93b707be01812a989c548db943479c838f` |
| ライセンス | 実質的な Public Domain。改造、他形式への変換、組込み、再配布が認められている |
| ライセンスの原文 | [`source/LICENSE`](source/LICENSE)。文中の作者一覧は [`source/AUTHORS`](source/AUTHORS) |

2026-12-26 に、配布元のページと配布物の両方で確かめました。
`LICENSE` と `AUTHORS` は、文字コードだけを EUC-JP から UTF-8 に変えています。

## 元データ

`source/*.bdf.gz` は、配布物の `bdf/` にあるファイルを gzip で縮めただけのものです。

| ファイル | 使う文字 | 展開後の SHA-256 |
|---|---|---|
| `shnmk12.bdf.gz` | 全角（JIS X 0208 の全6879字） | `17b0fa218105027f1d6615af3e5e46c2d0fbb2a6ac2fa2f7e5d39dff92d2116f` |
| `shnm6x12a.bdf.gz` | 半角の英数字と記号 | `827e96d1a118af5ce80410de78628ed8a74a522ee2fc85e83de6deb8aa37fec1` |
| `shnm6x12r.bdf.gz` | 半角カタカナ | `bd54dc33f9caa588183c161a23f374def17be24d28417040cd277c264e4a07e4` |

## 作り直し方

```bash
cd common/font && go generate
```

`runes.bin`（符号位置の一覧）と `glyphs.bin`（字形）ができます。
変換プログラムは [`cmd/fontgen`](../cmd/fontgen) です。JIS から Unicode への変換に `golang.org/x/text` を使うので、
ゲームのビルドに依存が増えないよう、モジュールを分けて `go.work` にも入れていません。

コミットしたデータが元データと一致するかは、次で確かめられます。

```bash
cd common/cmd/fontgen && GOWORK=off go test .
```

## データの置き場所

合計は約183KBです。`string` に埋め込むので、TinyGo は中身を ROM に置きます。
`[]byte` に変えると RAM に写されるので、変えないでください。
TinyGo 0.41.1 の `-size full` では、このパッケージの RAM 使用量は 0 バイトでした。
