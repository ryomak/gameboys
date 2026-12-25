package memory

import (
	"runtime/volatile"
	"unsafe"
)

// RegWAITCNT はカートリッジの読み書きの待ち時間を決めるレジスタ
const RegWAITCNT = 0x04000204

// ROM の待ちを最初の読み出し3、連続2回目以降1にし、プリフェッチを有効にする値。
// 市販のカートリッジで広く使われる設定。
const waitcntFastROM = 0x4317

// EnableFastROM ROMの読み出しを速くする。
// コードも ROM から実行するため、全体が速くなる。ゲームの最初に1回呼ぶ。
func EnableFastROM() {
	(*volatile.Register16)(unsafe.Pointer(uintptr(RegWAITCNT))).Set(waitcntFastROM)
}
