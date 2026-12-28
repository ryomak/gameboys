// Package protocol は、ゲームと storyd が受け渡すデータの形式を扱う。
//
// 1件は次の並びで、数値はすべてリトルエンディアン。
//
//	0  4  目印 "GBS1"
//	4  4  番号
//	8  4  本文のバイト数
//	12 4  番号、バイト数、本文の CRC-32 (IEEE)
//	16 n  本文
package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
)

const (
	HeaderSize = 16
	MaxPayload = 2048
	MaxFrame   = HeaderSize + MaxPayload
)

var (
	ErrTooLong   = errors.New("protocol: 本文が上限を超えている")
	ErrTruncated = errors.New("protocol: データが途中で切れている")
	ErrCorrupt   = errors.New("protocol: データが壊れている")
)

var magic = []byte("GBS1")

// Message は受け渡す1件分のデータ。返事には、元と同じ番号を付ける。
type Message struct {
	Number  uint32
	Payload []byte
}

func checksum(frame []byte) uint32 {
	return crc32.Update(crc32.ChecksumIEEE(frame[4:12]), crc32.IEEETable, frame[HeaderSize:])
}

// Encode は1件分のバイト列を作る。
func Encode(number uint32, payload []byte) ([]byte, error) {
	if len(payload) > MaxPayload {
		return nil, ErrTooLong
	}
	frame := make([]byte, HeaderSize+len(payload))
	copy(frame, magic)
	binary.LittleEndian.PutUint32(frame[4:], number)
	binary.LittleEndian.PutUint32(frame[8:], uint32(len(payload)))
	copy(frame[HeaderSize:], payload)
	binary.LittleEndian.PutUint32(frame[12:], checksum(frame))
	return frame, nil
}

// Decode は data の先頭から1件を読み、読んだバイト数とともに返す。
func Decode(data []byte) (Message, int, error) {
	if len(data) < HeaderSize {
		return Message{}, 0, ErrTruncated
	}
	if !bytes.HasPrefix(data, magic) {
		return Message{}, 0, ErrCorrupt
	}
	length := binary.LittleEndian.Uint32(data[8:])
	if length > MaxPayload {
		return Message{}, 0, ErrTooLong
	}
	size := HeaderSize + int(length)
	if len(data) < size {
		return Message{}, 0, ErrTruncated
	}
	frame := data[:size]
	if binary.LittleEndian.Uint32(frame[12:]) != checksum(frame) {
		return Message{}, 0, ErrCorrupt
	}
	return Message{
		Number:  binary.LittleEndian.Uint32(frame[4:]),
		Payload: bytes.Clone(frame[HeaderSize:]),
	}, size, nil
}

// Decoder は、分割されて届くバイト列から1件ずつ取り出す。
type Decoder struct {
	buf []byte
}

// Write は届いたバイト列を足す。
func (d *Decoder) Write(p []byte) {
	d.buf = append(d.buf, p...)
}

// Next は次の1件を返す。続きが届いていなければ ErrTruncated を返す。
// それ以外のエラーでは壊れた1件を捨てており、続けて呼べば次の1件を探す。
func (d *Decoder) Next() (Message, error) {
	d.skipToMagic()
	m, size, err := Decode(d.buf)
	switch err {
	case nil:
		d.buf = d.buf[size:]
	case ErrTruncated:
	default:
		d.buf = d.buf[1:]
	}
	return m, err
}

func (d *Decoder) skipToMagic() {
	for i := range d.buf {
		rest := d.buf[i:]
		if bytes.HasPrefix(rest, magic) || bytes.HasPrefix(magic, rest) {
			d.buf = rest
			return
		}
	}
	d.buf = nil
}
