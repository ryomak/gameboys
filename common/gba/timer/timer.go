// Package timer は、ハードウェアのタイマーで時間を数える。
package timer

import (
	"runtime/volatile"
	"unsafe"
)

// タイマー2と3のレジスタ
const (
	RegTM2CNT_L = 0x04000108
	RegTM2CNT_H = 0x0400010A
	RegTM3CNT_L = 0x0400010C
	RegTM3CNT_H = 0x0400010E
)

const (
	enable      = 1 << 7
	countUp     = 1 << 2 // 前のタイマーがあふれるたびに1つ数える
	prescaler64 = 1      // 64サイクルごとに1つ数える

	// 1フレームは 280896 サイクルで、64 で割り切れる。
	ticksPerFrame = 280896 / 64
)

// StartFrames は、Frames が返すフレーム数を0から数え始める。タイマー2と3を使う。
func StartFrames() {
	register(RegTM2CNT_H).Set(0)
	register(RegTM3CNT_H).Set(0)
	register(RegTM2CNT_L).Set(0x10000 - ticksPerFrame)
	register(RegTM3CNT_L).Set(0)
	register(RegTM3CNT_H).Set(enable | countUp)
	register(RegTM2CNT_H).Set(enable | prescaler64)
}

// Frames は、StartFrames からたったフレーム数を返す。描画に何フレームかかっても、数え落とさない。
// 65536 で0に戻るので、差は uint16 のまま引いて求める。
func Frames() uint16 {
	return register(RegTM3CNT_L).Get()
}

func register(address uintptr) *volatile.Register16 {
	return (*volatile.Register16)(unsafe.Pointer(address))
}
