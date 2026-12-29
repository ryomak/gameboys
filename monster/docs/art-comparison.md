# 絵の変更前後

[変更前の記録](art-baseline.md)と同じ場面を、`monster/` で `make preview PREVIEW=docs/images/after` を実行して描いた。戦闘はヒダネコとソヨスズメ。草原は (11, 9) から見た画面。

| 場面 | 変更前 | 変更後 |
|---|---|---|
| タイトル | ![変更前のタイトル](images/before/title.png) | ![変更後のタイトル](images/after/title.png) |
| 相棒の選択 | ![変更前の相棒の選択](images/before/partner.png) | ![変更後の相棒の選択](images/after/partner.png) |
| 町 | ![変更前の町](images/before/town.png) | ![変更後の町](images/after/town.png) |
| 草原 | ![変更前の草原](images/before/grassland.png) | ![変更後の草原](images/after/grassland.png) |
| 戦闘の文章 | ![変更前の戦闘の文章](images/before/battle-message.png) | ![変更後の戦闘の文章](images/after/battle-message.png) |
| 行動の選択 | ![変更前の行動の選択](images/before/battle-command.png) | ![変更後の行動の選択](images/after/battle-command.png) |
| 技が3つ | ![変更前の技が3つ](images/before/battle-moves3.png) | ![変更後の技が3つ](images/after/battle-moves3.png) |
| 技が4つ | ![変更前の技が4つ](images/before/battle-moves4.png) | ![変更後の技が4つ](images/after/battle-moves4.png) |
| 能力 | ![変更前の能力](images/before/status.png) | ![変更後の能力](images/after/status.png) |

[全モンスターの変更前](images/before/monsters.png)と[変更後](images/after/monsters.png)、[歩行の変更前](art-baseline.md#1マスの歩き)と[変更後](people-art.md#1マスの歩き)も同じ手順で書き出した。

## 絵の基準

色数は各色5ビットにした後の実測値で、透過色を除く。リンク先に陰影とパレットの割り当てを示す。

| 絵 | 画素 | 色数 |
|---|---|---|
| [モンスター](monster-art.md) | 64×64 | 14〜35 |
| [町と草原の人物](people-art.md) | 16×32 | 12〜19 |
| [地形](terrain-art.md) | 16×16 | 草3、道と水4、草むら3〜4、花8。境目の原画は4〜8 |
| [木](tree-art.md) | 32×32 | 10 |
| [建物](building-art.md) | 64×48 | 15〜16 |

## 描き直しとROM

| 項目 | 変更前 | 変更後 |
|---|---:|---:|
| 町を1マス歩く | 12〜15フレーム | 12フレーム |
| 草原を1マス歩く | 12〜13フレーム | 12フレーム |
| 戦闘でHPの棒を1回描き直す | 6〜7フレーム | 8フレーム |
| ROM | 110,096バイト | 258,560バイト |

[初回の測り方](art-baseline.md#測り方)に従い、TinyGo 0.39.0、Go 1.23.12 で `GOWORK=off make build-monster` を実行し、`wc -c bin/monster.gba` で数えた。初回以降に加わったマップやモンスターも含む。

今回の環境では mGBA 0.11.0 の画面を開けなかったため、libmgba 0.10.5 のコアを使った。1フレーム進めるごとに [frames.lua](../../tools/artpreview/frames.lua) のコールバックを呼び、同じキー操作と表示面の切り替え間隔で10回測った。10回とも同じ戦闘になり、HPの棒の更新は連続8区間とも8フレームだった。相手や文章による幅は未確認。

歩行は町の木の奥や草原の木が多い場所を含め、縦横とも1回3フレーム、4回で1マス。キーを読むまでの待ちと、草むらで戦闘に切り替わる最後の区間は含めない。町の開始画面はROMとプレビューで全画素が一致した。

## 施設の操作

ROMで道具屋、休み所、預かり所の順に、扉と看板の前で上を押し、A で開いて B で戻った。6か所とも移動は止まり、同じ建物では同じメニューが開いた。この順で10周し、60回の開閉を完了した。
