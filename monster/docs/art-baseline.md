# 絵を描き直す前の記録

絵を描き直す前後を比べるための、変更前の画面、絵の大きさと色数、描き直しの速さ、ROM の大きさ。2026-12-29 に、コミット `70773df` のゲームで測った。

## 画面

| タイトル | 相棒の選択 |
|---|---|
| ![タイトル](images/before/title.png) | ![相棒の選択](images/before/partner.png) |

| 町 | 草原 |
|---|---|
| ![町](images/before/town.png) | ![草原](images/before/grassland.png) |

| 戦闘の文章 | 戦闘の行動 |
|---|---|
| ![戦闘の文章](images/before/battle-message.png) | ![戦闘の行動](images/before/battle-command.png) |

| 3つの技 | 4つの技 |
|---|---|
| ![3つの技](images/before/battle-moves3.png) | ![4つの技](images/before/battle-moves4.png) |

| 能力 |
|---|
| ![能力](images/before/status.png) |

### 全モンスター

左が相手の側、右が味方の側の絵。

![全モンスター](images/before/monsters.png)

### 1マスの歩き

左端が歩く前。その右に、更新1回ごとの画面が、着くまで4枚並ぶ。

| 向き | 画面 |
|---|---|
| 下 | ![下に歩く](images/before/walk-down.png) |
| 上 | ![上に歩く](images/before/walk-up.png) |
| 左 | ![左に歩く](images/before/walk-left.png) |
| 右 | ![右に歩く](images/before/walk-right.png) |

## 絵の大きさと色数

色数は、GBA の各色5bit に丸めたあとの数で、透過色を含まない。`tile` はマップの1マス、`hero` は主人公、`title` はタイトルの絵。

| 絵 | 大きさ | 色数 |
|---|---|---|
| title | 16x16 | 3 |
| hero down | 16x16 | 6 |
| hero up | 16x16 | 6 |
| hero left | 16x16 | 6 |
| hero right | 16x16 | 6 |
| tile ground | 16x16 | 2 |
| tile path | 16x16 | 2 |
| tile flower | 16x16 | 4 |
| tile tall grass | 16x16 | 2 |
| tile tree | 16x16 | 4 |
| tile water | 16x16 | 2 |
| tile roof | 16x16 | 2 |
| tile wall | 16x16 | 5 |
| tile door | 16x16 | 5 |
| tile rest sign | 16x16 | 5 |
| tile shop sign | 16x16 | 5 |
| tile storage sign | 16x16 | 5 |
| tile fusion sign | 16x16 | 5 |
| tile villager | 16x16 | 7 |
| ヒダネコ | 48x48 | 8 |
| シズクラゲ | 48x48 | 6 |
| ツタマル | 48x48 | 9 |
| ソヨスズメ | 48x48 | 7 |
| ツチコロン | 48x48 | 9 |
| ワタポコ | 48x48 | 7 |
| モクヒツジ | 48x48 | 7 |
| スナフクロ | 48x48 | 8 |

モンスターの味方の側と、主人公の左向き（`hero left`）は、左右を返しただけの絵。

## 描き直しの速さ

表示面が切り替わる間隔を、mGBA で数えた。1フレームは約 1/60 秒。

| 場面 | 1回の描き直し | 1マス（4回） |
|---|---|---|
| 町を歩く | 3〜4フレーム | 12〜15フレーム |
| 草原を歩く | 3〜4フレーム | 12〜13フレーム |
| 戦闘 | 6〜7フレーム | - |

- 歩きで4フレームかかるのは、画面が横に動き、左右の端に欠けたマスが出るとき。画面が止まっているときと縦に動くときは、いつも3フレーム
- 戦闘の値は、攻撃のあとに HP の棒が動く間の、続けて7〜11回の描き直しを、10回測って取った。出会う相手と文章で変わり、6フレームが続く回と7フレームが続く回があった
- 戦闘のカーソルの移動とメニューの切り替えは、キーを押してから画面が変わるまで9フレーム。キーを読むまでの待ちを含む

## ROM の大きさ

110,096 バイト（`bin/monster.gba`）

## 測り方

| ツール | 版 |
|---|---|
| TinyGo | 0.39.0 |
| Go | 1.23.12 |
| mGBA | 0.11.0（macOS の公式配布版） |

### 画面、大きさ、色数

`monster/` で実行する。書き出し先がなければ作り、同じ名前の PNG は上書きする。表は標準出力に出る。

```bash
make preview                              # bin/preview/ に書き出す
make preview PREVIEW=docs/images/after    # 書き出し先を変える
```

色は mGBA と同じ式で画面の色に直している。タイトル、相棒の選択、町の画像は、mGBA で撮った画面と全画素が一致した。草原と戦闘は乱数と位置で画面が変わるため、同じ操作を `game` に与えて描いた画面と比べ、一致した。4つの技、能力、歩く途中の画面は、mGBA とは比べていない。

### フレーム数

リポジトリの一番上で実行する。`mGBA` は 0.11.0 以上の実行ファイル。`--script` は 0.10 系にはない。

```bash
make build-monster
mkdir -p /tmp/monster-frames
OUT=/tmp/monster-frames mGBA -C fpsTarget=300 -C audioSync=0 -C videoSync=0 \
  --script tools/artpreview/frames.lua bin/monster.gba
```

ゲームを自動で操作し、`frames.txt` の最後に `done` と出たら終わり。mGBA は手で閉じる。`fpsTarget` は早回しの指定。60 でも測り、歩きの間隔は 300 と同じだった。

出会う相手は、起動のたびに変わる。戦闘は何度か測って幅を見る。

毎フレーム DISPCNT（`0x04000000`）の bit 4 を読み、変わったフレームを記録する。`gaps` が描き直しの間隔、`first` がキーを押してから最初に変わるまでのフレーム数。1マスは `gaps` の続く4つの合計になる。草原の歩きの最後だけ `gaps` が 7 になるのは、出会って戦闘の画面に変わったとき。

### ROM

```bash
make build-monster && wc -c bin/monster.gba
```
