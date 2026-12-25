package protocol_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/story/protocol"
)

func mustEncode(t *testing.T, number uint32, payload []byte) []byte {
	t.Helper()
	frame, err := protocol.Encode(number, payload)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return frame
}

func TestRoundTrip(t *testing.T) {
	tests := map[string][]byte{
		"空":        {},
		"日本語を含む文章": []byte("こんにちは、GBA。\n「物語」を始めます🎮"),
		"上限ちょうど":   []byte(strings.Repeat("あ", protocol.MaxPayload/3) + strings.Repeat("x", protocol.MaxPayload%3)),
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			got, size, err := protocol.Decode(mustEncode(t, 0xfedcba98, payload))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if got.Number != 0xfedcba98 || !bytes.Equal(got.Payload, payload) {
				t.Errorf("got number=%x payload=%q", got.Number, got.Payload)
			}
			if want := protocol.HeaderSize + len(payload); size != want {
				t.Errorf("size = %d, want %d", size, want)
			}
		})
	}
}

func TestEncodeRejectsTooLong(t *testing.T) {
	_, err := protocol.Encode(1, make([]byte, protocol.MaxPayload+1))
	if !errors.Is(err, protocol.ErrTooLong) {
		t.Errorf("err = %v, want ErrTooLong", err)
	}
}

func TestDecodeRejectsTooLong(t *testing.T) {
	frame := mustEncode(t, 1, make([]byte, protocol.MaxPayload))
	// 長さは 8 バイト目からのリトルエンディアン
	frame[8]++
	if _, _, err := protocol.Decode(append(frame, 0)); !errors.Is(err, protocol.ErrTooLong) {
		t.Errorf("err = %v, want ErrTooLong", err)
	}
}

func TestDecodeRejectsEveryTruncation(t *testing.T) {
	frame := mustEncode(t, 1, []byte("途中で切れる文章"))
	for n := range frame {
		if _, _, err := protocol.Decode(frame[:n]); !errors.Is(err, protocol.ErrTruncated) {
			t.Errorf("%d バイトで切断: err = %v, want ErrTruncated", n, err)
		}
	}
}

func TestDecodeRejectsEveryBitFlip(t *testing.T) {
	frame := mustEncode(t, 1, []byte("壊れる文章"))
	for i := 0; i < len(frame)*8; i++ {
		broken := bytes.Clone(frame)
		broken[i/8] ^= 1 << (i % 8)
		if m, _, err := protocol.Decode(broken); err == nil {
			t.Errorf("ビット %d の破損を見逃した: %+v", i, m)
		}
	}
	broken := bytes.Clone(frame)
	broken[len(broken)-1] ^= 1
	if _, _, err := protocol.Decode(broken); !errors.Is(err, protocol.ErrCorrupt) {
		t.Errorf("err = %v, want ErrCorrupt", err)
	}
}

func TestDecoderReassemblesAnySplit(t *testing.T) {
	stream := append(mustEncode(t, 1, []byte("最初の文章")), mustEncode(t, 2, []byte("次の文章"))...)
	for size := 1; size <= len(stream); size++ {
		var d protocol.Decoder
		var got []string
		for rest := stream; len(rest) > 0; {
			n := min(size, len(rest))
			d.Write(rest[:n])
			rest = rest[n:]
			for {
				m, err := d.Next()
				if errors.Is(err, protocol.ErrTruncated) {
					break
				}
				if err != nil {
					t.Fatalf("%d バイトずつ: %v", size, err)
				}
				got = append(got, string(m.Payload))
			}
		}
		if strings.Join(got, "|") != "最初の文章|次の文章" {
			t.Fatalf("%d バイトずつ: got %q", size, got)
		}
	}
}

func TestDecoderRecoversAfterCorruption(t *testing.T) {
	broken := mustEncode(t, 1, []byte("壊れた文章"))
	broken[len(broken)-1] ^= 1
	tooLong := mustEncode(t, 2, nil)
	tooLong[11] = 0xff

	var d protocol.Decoder
	d.Write([]byte("ごみ"))
	d.Write(broken)
	d.Write(tooLong)
	d.Write(mustEncode(t, 3, []byte("正しい文章")))

	var errs []error
	for {
		m, err := d.Next()
		if errors.Is(err, protocol.ErrTruncated) {
			t.Fatalf("正しい文章を取り出せない: %v", errs)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if m.Number != 3 || string(m.Payload) != "正しい文章" {
			t.Fatalf("got %d %q", m.Number, m.Payload)
		}
		break
	}
	joined := errors.Join(errs...)
	if !errors.Is(joined, protocol.ErrCorrupt) || !errors.Is(joined, protocol.ErrTooLong) {
		t.Errorf("破損が報告されない: %v", errs)
	}
}
