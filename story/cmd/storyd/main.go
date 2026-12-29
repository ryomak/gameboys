// storyd は、mGBA の Lua を通してゲームとやり取りする補助プログラム。
package main

import (
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	c, err := parseConfig(os.Args[1:], os.Getenv)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	logger := newLogger(os.Stderr, c.key)
	if err != nil {
		logger.Fatal(err)
	}
	l, err := listen(c.port)
	if err != nil {
		logger.Fatalf("待ち受けを始められません: %v", err)
	}
	logger.Printf("待ち受け中: %s モード=%s", l.Addr(), c.mode)
	logger.Fatal(serve(l, newResponder(c, logger), logger))
}

func newResponder(c config, logger *log.Logger) responder {
	switch c.mode {
	case modeRoundtrip:
		return roundtripResponder(logger)
	case modeFake:
		return newTeller(author{newFake(c.fakeDelay, c.fakeResults, logger), c.timeout, logger}, c.prefetch).respond
	default:
		logger.Printf("モデル=%s 待ち時間の上限=%v 先読み=%t", c.model, c.timeout, c.prefetch)
		return newTeller(author{newClaude(c.key, c.model, c.effort), c.timeout, logger}, c.prefetch).respond
	}
}

// newLogger は、secret を伏せて書くロガーを返す。API のエラー文など、外から来た文章に含まれていても残さない。
func newLogger(w io.Writer, secret string) *log.Logger {
	if secret != "" {
		w = redactor{w, strings.NewReplacer(secret, "[伏せた API キー]")}
	}
	return log.New(w, "storyd: ", log.LstdFlags)
}

type redactor struct {
	w        io.Writer
	replacer *strings.Replacer
}

func (r redactor) Write(p []byte) (int, error) {
	if _, err := r.replacer.WriteString(r.w, string(p)); err != nil {
		return 0, err
	}
	return len(p), nil
}
