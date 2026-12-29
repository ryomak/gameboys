package message

import (
	"encoding/binary"
	"slices"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/engine"
)

func appendUint32(data []byte, v uint32) []byte {
	return binary.LittleEndian.AppendUint32(data, v)
}

func appendText(data []byte, s string) []byte {
	return append(binary.LittleEndian.AppendUint16(data, uint16(len(s))), s...)
}

func appendTexts(data []byte, texts []string) []byte {
	data = append(data, byte(len(texts)))
	for _, s := range texts {
		data = appendText(data, s)
	}
	return data
}

func appendChoice(data []byte, c engine.Choice) []byte {
	data = appendText(data, c.Text)
	data = append(data, byte(c.Effect.Health), byte(c.Effect.Trust))
	data = appendText(data, c.Effect.Gain)
	return appendText(data, c.Effect.Lose)
}

// reader は本文を先頭から読む。足りなくなった後はゼロ値を返し続け、done が false になる。
type reader struct {
	rest  []byte
	short bool
}

// done は、過不足なく読み終えたかを返す。
func (r *reader) done() bool { return !r.short && len(r.rest) == 0 }

func (r *reader) take(n int) []byte {
	if r.short || n > len(r.rest) {
		r.short = true
		return nil
	}
	data := r.rest[:n]
	r.rest = r.rest[n:]
	return data
}

func (r *reader) byte() byte {
	if data := r.take(1); data != nil {
		return data[0]
	}
	return 0
}

func (r *reader) int8() int32 { return int32(int8(r.byte())) }

func (r *reader) uint32() uint32 {
	if data := r.take(4); data != nil {
		return binary.LittleEndian.Uint32(data)
	}
	return 0
}

func (r *reader) text() string {
	if size := r.take(2); size != nil {
		return string(r.take(int(binary.LittleEndian.Uint16(size))))
	}
	return ""
}

func (r *reader) texts() []string {
	var texts []string
	for n := r.byte(); n > 0 && !r.short; n-- {
		texts = append(texts, r.text())
	}
	return texts
}

func (r *reader) choice() engine.Choice {
	return engine.Choice{
		Text:   r.text(),
		Effect: engine.Effect{Health: r.int8(), Trust: r.int8(), Gain: r.text(), Lose: r.text()},
	}
}

// endingNumber は、結末の種類を 1 から数えた番号にする。種類がなければ 0。
func endingNumber(kind engine.Ending) byte {
	return byte(slices.Index(engine.Endings(), kind) + 1)
}

func endingOf(number byte) (engine.Ending, bool) {
	endings := engine.Endings()
	if number == 0 {
		return "", true
	}
	if int(number) > len(endings) {
		return "", false
	}
	return endings[number-1], true
}

func (r *reader) scene() Scene {
	var s Scene
	s.Text = r.text()
	for n := r.byte(); n > 0 && !r.short; n-- {
		s.Choices = append(s.Choices, r.choice())
	}
	s.Background = background.ID(r.byte())
	s.Summary = r.text()
	return s
}
