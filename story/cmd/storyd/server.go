package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"sync"
	"unicode/utf8"

	"github.com/ryomak/gameboys/story/protocol"
	"github.com/ryomak/gameboys/story/roundtrip"
)

// responder は、届いた1件への返事を protocol の1件分のバイト列で返す。
type responder func(ctx context.Context, m protocol.Message) ([]byte, error)

// listen は自分の PC からの接続だけを受け付ける。
func listen(port uint16) (net.Listener, error) {
	return net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))))
}

func serve(l net.Listener, respond responder, logger *log.Logger) error {
	for {
		conn, err := l.Accept()
		if err != nil {
			return fmt.Errorf("接続を受け付けられません: %w", err)
		}
		go func() {
			defer conn.Close()
			logger.Printf("接続: %s", conn.RemoteAddr())
			logger.Printf("切断: %s: %v", conn.RemoteAddr(), handle(conn, respond, logger))
		}()
	}
}

func handle(conn net.Conn, respond responder, logger *log.Logger) error {
	var replies sync.WaitGroup
	defer replies.Wait()

	var decoder protocol.Decoder
	buf := make([]byte, protocol.MaxFrame)
	for {
		n, readErr := conn.Read(buf)
		decoder.Write(buf[:n])
		for {
			m, err := decoder.Next()
			if errors.Is(err, protocol.ErrTruncated) {
				break
			}
			if err != nil {
				logger.Printf("読めないデータを捨てました: %v", err)
				continue
			}
			// 物語を作るのは長くかかる。待つ間に届いた別の依頼を遅らせないよう、1件ずつ並行して答える。
			replies.Add(1)
			go func() {
				defer replies.Done()
				reply(conn, respond, m, logger)
			}()
		}
		if readErr == io.EOF {
			return errors.New("相手が接続を閉じました")
		}
		if readErr != nil {
			return readErr
		}
	}
}

func reply(w io.Writer, respond responder, m protocol.Message, logger *log.Logger) {
	frame, err := respond(context.Background(), m)
	if err != nil {
		logger.Printf("返事をしません 番号=%d: %v", m.Number, err)
		return
	}
	if _, err := w.Write(frame); err != nil {
		logger.Printf("返事を送れません 番号=%d: %v", m.Number, err)
	}
}

func roundtripResponder(logger *log.Logger) responder {
	return func(_ context.Context, m protocol.Message) ([]byte, error) {
		if !utf8.Valid(m.Payload) {
			return nil, errors.New("UTF-8 の文章ではありません")
		}
		text := string(m.Payload)
		answer := roundtrip.Reply(text)
		logger.Printf("往復 番号=%d: 受信 %q、返信 %q", m.Number, text, answer)
		return protocol.Encode(m.Number, []byte(answer))
	}
}
