// Package sram は、カートリッジの SRAM を読み書きする。
// 仕様と出典は docs/sram.md にある。
package sram

import (
	"runtime/volatile"
	"unsafe"

	"github.com/ryomak/gameboys/common/gba/memory"
)

const (
	// Size は、SRAM の容量。
	Size = 32 * 1024

	base = 0x0E000000

	// 待ちを 8 サイクルにする、WAITCNT のビット 0-1 の値。
	slowestWait = 3
)

// backupID は、エミュレータや書き込み機が、ROM の中から探してセーブの種類を知る文字列。
// 4の倍数の番地に置く決まりなので、大きさ0の uint32 の配列で位置をそろえる。
var backupID = struct {
	_    [0]uint32
	text [12]byte
}{text: [12]byte{'S', 'R', 'A', 'M', '_', 'V', 'n', 'n', 'n'}}

// Read は、SRAM の offset バイト目から len(dst) バイトを読む。範囲は Size に収めること。
func Read(dst []byte, offset int) {
	prepare()
	load(dst, base+uintptr(offset))
}

// Write は、SRAM の offset バイト目から src を書く。範囲は Size に収めること。
func Write(offset int, src []byte) {
	prepare()
	for i, v := range src {
		register(base + uintptr(offset+i)).Set(v)
	}
}

// load は、IWRAM に置いて実行する。SRAM を読む命令を ROM から実行してはならないため。
//
//go:section .iwram.sram
//go:noinline
func load(dst []byte, address uintptr) {
	for i := range dst {
		dst[i] = register(address + uintptr(i)).Get()
	}
}

func prepare() {
	// 読まないと、使われない変数として ROM から消される。
	volatile.LoadUint8(&backupID.text[0])
	(*volatile.Register16)(unsafe.Pointer(uintptr(memory.RegWAITCNT))).SetBits(slowestWait)
}

// register は、1バイトの読み書きの窓口を返す。SRAM は 8bit でしかつながっていない。
func register(address uintptr) *volatile.Register8 {
	return (*volatile.Register8)(unsafe.Pointer(address))
}
