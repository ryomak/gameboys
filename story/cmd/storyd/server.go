package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"unicode/utf8"

	"github.com/ryomak/gameboys/story/protocol"
	"github.com/ryomak/gameboys/story/roundtrip"
)

// listen は自分の PC からの接続だけを受け付ける。
func listen(port uint16) (net.Listener, error) {
	return net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))))
}

func serve(l net.Listener, logger *log.Logger) error {
	for {
		conn, err := l.Accept()
		if err != nil {
			return fmt.Errorf("接続を受け付けられません: %w", err)
		}
		go func() {
			defer conn.Close()
			logger.Printf("接続: %s", conn.RemoteAddr())
			logger.Printf("切断: %s: %v", conn.RemoteAddr(), handle(conn, logger))
		}()
	}
}

func handle(conn net.Conn, logger *log.Logger) error {
	var decoder protocol.Decoder
	buf := make([]byte, protocol.MaxFrame)
	for {
		n, readErr := conn.Read(buf)
		decoder.Write(buf[:n])
		if err := replyAll(conn, &decoder, logger); err != nil {
			return err
		}
		if readErr == io.EOF {
			return errors.New("相手が接続を閉じました")
		}
		if readErr != nil {
			return readErr
		}
	}
}

func replyAll(w io.Writer, decoder *protocol.Decoder, logger *log.Logger) error {
	for {
		m, err := decoder.Next()
		if errors.Is(err, protocol.ErrTruncated) {
			return nil
		}
		if err != nil {
			logger.Printf("読めないデータを捨てました: %v", err)
			continue
		}
		if !utf8.Valid(m.Payload) {
			logger.Printf("受信 番号=%d: UTF-8 の文章ではありません", m.Number)
			continue
		}
		text := string(m.Payload)
		logger.Printf("受信 番号=%d: %q", m.Number, text)

		reply := roundtrip.Reply(text)
		frame, err := protocol.Encode(m.Number, []byte(reply))
		if err != nil {
			logger.Printf("返信を作れません 番号=%d: %v", m.Number, err)
			continue
		}
		if _, err := w.Write(frame); err != nil {
			return fmt.Errorf("返信を送れません: %w", err)
		}
		logger.Printf("返信 番号=%d: %q", m.Number, reply)
	}
}
