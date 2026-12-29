//go:build tinygo

// Package mailbox は、mGBA の Lua とバイト列を受け渡すメモリ領域を扱う。
//
// 領域は大域変数なので、リンカが IWRAM に場所を確保する。ヒープや他の変数とは重ならない。
// 場所はビルドごとに変わる。Lua は IWRAM から目印を探し、続く「自分の番地」が
// 見つけた番地と一致することで本物と判断する。
//
// link は、Lua が storyd につながっている間、毎フレーム 1 を書く。
// ROM が 0 に戻すので、Lua が止まっても切断が分かる。
//
// 各方向の長さが 0 なら空。書く側は中身、長さの順に書き、読む側は読み終えたら 0 に戻す。
package mailbox

import (
	"runtime/volatile"
	"unsafe"

	"github.com/ryomak/gameboys/story/protocol"
)

// Capacity は1回に置けるバイト数。
const Capacity = protocol.MaxFrame

// "GBSTORY-MAILBOX1" をリトルエンディアンの4語に分けたもの。
var magic = [4]uint32{0x54534247, 0x2d59524f, 0x4c49414d, 0x31584f42}

// 並びを変えるときは story/bridge/bridge.lua も直す。
var box struct {
	magic    [4]volatile.Register32
	self     volatile.Register32
	capacity volatile.Register32
	outLen   volatile.Register32
	inLen    volatile.Register32
	link     volatile.Register32
	out      [Capacity]volatile.Register8
	in       [Capacity]volatile.Register8
}

// Init は領域を空にし、Lua から見つけられるようにする。
func Init() {
	box.outLen.Set(0)
	box.inLen.Set(0)
	box.link.Set(0)
	box.capacity.Set(Capacity)
	box.self.Set(uint32(uintptr(unsafe.Pointer(&box))))
	for i, word := range magic {
		box.magic[i].Set(word)
	}
}

// Alive は、前に呼んでから、Lua が storyd につながっていたかを返す。
func Alive() bool {
	alive := box.link.Get() != 0
	box.link.Set(0)
	return alive
}

// CanSend は、前に置いたデータを Lua が受け取り終えたかを返す。
func CanSend() bool {
	return box.outLen.Get() == 0
}

// Send は data を置く。CanSend が真で、data が Capacity 以下のときに呼ぶ。
func Send(data []byte) {
	for i, b := range data {
		box.out[i].Set(b)
	}
	box.outLen.Set(uint32(len(data)))
}

// Receive は届いているバイト列を取り出す。なければ nil を返す。
func Receive() []byte {
	length := box.inLen.Get()
	if length == 0 {
		// ここで 0 を書くと、読んだ直後に Lua が置いたデータを消してしまう。
		return nil
	}
	data := make([]byte, length)
	for i := range data {
		data[i] = box.in[i].Get()
	}
	box.inLen.Set(0)
	return data
}
