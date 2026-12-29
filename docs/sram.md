# SRAM へのセーブ

カートリッジの SRAM の仕様と、`common/gba/sram` での扱い方です。ほかの種類のセーブ用メモリとの比較は [hardware-spec.md](./hardware-spec.md#ゲームパックram-sramflash) にあります。

## 仕様

| 項目 | 内容 | 出典 |
|---|---|---|
| 番地と容量 | 0x0E000000〜0x0E007FFF の 32 KB | [1] |
| 読み書きの単位 | データバスが 8bit なので、`LDRB`、`LDRSB`、`STRB` だけを使う | [1] |
| DMA | 使えない。CPU からだけ読み書きできる | [2] |
| 待ち時間 | 8 サイクルにする。WAITCNT（0x04000204）のビット 0-1 に 3 を書く | [1] |
| 読む命令の置き場所 | WRAM。ROM に置いた命令から読んではならない。書くときは、この制限はない | [1] |

WAITCNT のビット 0-1 は、0 から順に 4、3、2、8 サイクルの待ちを表します。起動時の値は 0 です。実際の時間は、待ちに 1 サイクルを足した値になります。[3]

## 種類を判定する文字列

ROM のヘッダには、セーブ用メモリの種類を書く欄がありません。代わりに、エミュレータなどが ROM の中から次の文字列を探します。[4]

| 文字列 | 種類 |
|---|---|
| `SRAM_Vnnn` | SRAM 32 KB |
| `EEPROM_Vnnn` | EEPROM 512 バイトか 8 KB |
| `FLASH_Vnnn`、`FLASH512_Vnnn` | Flash 64 KB |
| `FLASH1M_Vnnn` | Flash 128 KB |

- 4 の倍数の番地に置き、長さが 4 の倍数になるよう 0 で埋める
- `nnn` は任天堂のライブラリの版。それ以外で作るときは、数字にせず `nnn` のままにするのがよい

mGBA は、この文字列ではなく、最初の読み書きで種類を決めます。0x0E000000 からの領域を読むか書くと SRAM になりますが、最初の操作が 0x0E005555 への書き込みだと Flash と判定します。[5] 書く前に一度読めば、避けられます。

## `common/gba/sram` での扱い

- `Read(dst, offset)` と `Write(offset, src)` は、1バイトずつ読み書きする
- どちらも、読み書きの前に WAITCNT のビット 0-1 だけを 3 にする。ROM の待ち時間の設定は変えない
- 読むループは IWRAM に置く。リンカスクリプトの `.iwram` を使うので、独自のスクリプトにもこの区画が要る
- `SRAM_Vnnn` は、`Read` か `Write` を使うゲームの ROM にだけ入る

SRAM の中身は、電池が切れると不定になります。読んだデータは、検査値で確かめてから使います。例は [monster のセーブの形式](../monster/docs/README.md#セーブの形式)にあります。

## 書き込み中の電源断

[GBATEK の SRAM/FRAM の仕様](https://mgba-emu.github.io/gbatek/#gba-cart-backup-sramfram)では、SRAM への書き込みは1バイト単位です。複数バイトの記録を上書きしている途中で電源が切れると、新旧のデータが混ざることがあります。

[monster の例](../monster/docs/README.md#セーブの形式)では、32 KB を半分ずつ使います。前の記録を残し、反対側に書いて読み直し、最後に完了の印を1バイトだけ書きます。2か所とも同じ電池で保持するため、電池切れには対応できません。

## 出典

1. [GBATEK: GBA Cart Backup SRAM/FRAM](https://problemkaputt.de/gbatek-gba-cart-backup-sram-fram.htm)
2. [GBATEK: GBA Memory Map](https://problemkaputt.de/gbatek-gba-memory-map.htm)
3. [GBATEK: GBA System Control](https://problemkaputt.de/gbatek-gba-system-control.htm)
4. [GBATEK: GBA Cart Backup IDs](https://problemkaputt.de/gbatek-gba-cart-backup-ids.htm)
5. [mGBA: src/gba/memory.c](https://github.com/mgba-emu/mgba/blob/master/src/gba/memory.c)
