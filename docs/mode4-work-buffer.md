# Mode 4 と作業用バッファ

画面は、EWRAM に置いた 38,400 バイトの作業用バッファ（`common/canvas`）に描き、描き終えてから VRAM へ送る（`common/gba/screen`）。その理由になる仕様をまとめる。

## VRAM は 8bit で書けない

- VRAM に書ける単位は 16bit か 32bit だけ。BG 用の VRAM に 8bit で書くと、同じ値が隣り合う2画素に入る（[GBATEK](https://problemkaputt.de/gbatek.htm) の「Writing 8bit Data to Video Memory」、[Tonc: bitmap modes](https://gbadev.net/tonc/bitmaps.html) の「VRAM vs. byte writes」）
- Mode 4 は1画素が 8bit なので、VRAM に直接1画素だけを書くことはできない
- EWRAM は 8bit で書ける（GBATEK の「Address Bus Width and CPU Read/Write Access Widths」）。1画素の描画は EWRAM で済ませ、VRAM へは DMA3 の 32bit 転送だけで書く

## 表示の切り替え

- Mode 4 の面は `0x06000000` と `0x0600A000` の2つ。DISPCNT の bit 4 で、表示する面を選ぶ（GBATEK の「LCD I/O Display Control」、Tonc の「GBA page flipping」）
- 1フレームは 228 ライン、280,896 サイクル。このうち VBlank は 68 ライン、83,776 サイクル（GBATEK の「LCD Dimensions and Timings」）
- `screen.Present` は、裏の面への転送、VBlank の開始待ち、表示する面の切り替えの順に行う。転送中の面は表示されないので、転送が VBlank に収まらなくても画面は乱れない

## 処理時間の目安

ここの数字は、GBATEK のアクセス時間と、TinyGo 0.39.0 の `-opt=z` が出した命令から計算した推定で、実測ではない。

| 処理 | サイクル |
|---|---|
| 作業用バッファから VRAM への DMA（32bit を 9,600 回、読み6 + 書き2） | 約 77,000 |
| 全画面を 32bit 単位で塗る（`Canvas.Clear`） | 約 200,000 |

- 合わせると1フレームに近い。毎フレーム全画面を描き直すと、60fps に収まらない見込みになる。画面が変わったときだけ描き直す
- TinyGo の `-opt=z` では、`copy` が1バイトずつのループになる。全画面のような大きな範囲には使わない

## メモリの置き場所

TinyGo の GBA 用の設定（[gameboy-advance.ld](https://github.com/tinygo-org/tinygo/blob/v0.39.0/targets/gameboy-advance.ld)）では、次のように置かれる。

| 種類 | 場所 |
|---|---|
| スタック（[後述](#スタックの制約)）、パッケージ変数（`.data`、`.bss`） | IWRAM（32KB から割り込み用の 96 バイトを引いた分） |
| ヒープ | EWRAM（256KB） |

作業用バッファは IWRAM に入らないので、`canvas.New` を `main` の中で1回だけ呼び、ヒープに置いて使い回す。パッケージ変数の初期値で呼ぶと、静的な変数になって IWRAM に置かれ、リンクが `will not fit in region 'iwram'` で失敗する。

確かめるには、ゲームのディレクトリで次を実行し、`ram` の合計が 38,400 バイトより十分に小さいことを見る。`-target` には、そのゲームの `Makefile` の `TARGET` と同じ値を渡す。`monster` は `target/monster.json` を使う。

```bash
tinygo build -o /tmp/game.elf -target=gameboy-advance -opt=z -size=full .
```

### スタックの制約

標準の `gameboy-advance` は、スタック用に 3KB（割り込み用 1KB、通常用 2KB）を取るが、通常のスタックとして安全に使えるのは実質 1KB しかない。スタックは番地の小さいほうへ伸びるのに、始まり（`_stack_top`）が領域の終わりではなく、IWRAM の先頭から 1KB の所（`0x03000400`）に置かれるため。

1KB を超えると IWRAM の手前にあふれ、EWRAM の末尾にある GC の管理表を壊す。エラーは出ず、しばらく遊んだあとに画面が止まることがある。

| ゲーム | `-target` | 通常のスタック |
|---|---|---|
| `monster` | `target/monster.json` | 16KB |
| 標準の設定を使うゲーム | `gameboy-advance` | 実質 1KB |

標準の設定のゲームで原因の分からない停止が起きたら、まずスタックを疑う。直し方は `monster/target/monster.ld` にある。
