package main

import (
	"bytes"
	"errors"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ryomak/gameboys/story/protocol"
)

const testKey = "sk-ant-test-0123456789"

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func start(t *testing.T, args ...string) (net.Addr, *syncBuffer) {
	t.Helper()
	l, err := listen(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	logs := &syncBuffer{}
	c, err := parseConfig(append([]string{"-port", "0"}, args...), func(name string) string {
		if name == keyVariable {
			return testKey
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	logger := newLogger(logs, c.key)
	go serve(l, newResponder(c, logger), logger)
	return l.Addr(), logs
}

// client は、storyd につないだゲーム側の代わり。続けて届いた応答を失わないよう、decoder を接続ごとに持つ。
type client struct {
	net.Conn
	decoder protocol.Decoder
}

func dial(t *testing.T, addr net.Addr) *client {
	t.Helper()
	conn, err := net.Dial("tcp", addr.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	return &client{Conn: conn}
}

// next は、次に届く1件を返す。
func (c *client) next(t *testing.T) protocol.Message {
	t.Helper()
	buf := make([]byte, protocol.MaxFrame)
	for {
		m, err := c.decoder.Next()
		if err == nil {
			return m
		}
		if !errors.Is(err, protocol.ErrTruncated) {
			t.Fatal(err)
		}
		n, err := c.Read(buf)
		if err != nil {
			t.Fatal(err)
		}
		c.decoder.Write(buf[:n])
	}
}

func encode(t *testing.T, number uint32, text string) []byte {
	t.Helper()
	frame, err := protocol.Encode(number, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

func TestReplyKeepsNumberAndAddsWords(t *testing.T) {
	addr, logs := start(t, "-mode", "roundtrip")
	conn := dial(t, addr)
	for _, b := range encode(t, 7, "こんにちは") {
		if _, err := conn.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	want := "こんにちは、と storyd が受け取りました。"
	if m := conn.next(t); m.Number != 7 || string(m.Payload) != want {
		t.Errorf("got %d %q", m.Number, m.Payload)
	}
	if !strings.Contains(logs.String(), "こんにちは") {
		t.Errorf("受け取った文章がログにない: %q", logs.String())
	}
}

func TestBrokenDataIsLoggedAndSkipped(t *testing.T) {
	addr, logs := start(t, "-mode", "roundtrip")
	conn := dial(t, addr)
	broken := encode(t, 1, "壊れた文章")
	broken[len(broken)-1] ^= 1
	conn.Write(broken)
	conn.Write(encode(t, 2, "\xff"))
	conn.Write(encode(t, 3, "正しい文章"))

	want := "正しい文章、と storyd が受け取りました。"
	if m := conn.next(t); m.Number != 3 || string(m.Payload) != want {
		t.Errorf("got %d %q", m.Number, m.Payload)
	}
	if !strings.Contains(logs.String(), protocol.ErrCorrupt.Error()) {
		t.Errorf("破損がログにない: %q", logs.String())
	}
}

func TestListensOnLoopbackOnly(t *testing.T) {
	addr, _ := start(t, "-mode", "roundtrip")
	tcp := addr.(*net.TCPAddr)
	if !tcp.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Errorf("待ち受け先 = %v, want 127.0.0.1", tcp.IP)
	}
}
