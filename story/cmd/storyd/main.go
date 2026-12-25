// storyd は、mGBA の Lua を通してゲームとやり取りする補助プログラム。
package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	port := flag.Uint("port", 8765, "待ち受けるポート番号。変えるときは story/bridge/bridge.lua の PORT も同じ値にする")
	mode := flag.String("mode", "roundtrip", "動作モード。roundtrip は受け取った文章に決まった語を付けて返す")
	flag.Parse()

	logger := log.New(os.Stderr, "storyd: ", log.LstdFlags)
	if *mode != "roundtrip" {
		logger.Fatalf("未対応のモードです: %q", *mode)
	}
	if *port > 65535 {
		logger.Fatalf("ポート番号が範囲外です: %d", *port)
	}
	l, err := listen(uint16(*port))
	if err != nil {
		logger.Fatalf("待ち受けを始められません: %v", err)
	}
	logger.Printf("待ち受け中: %s", l.Addr())
	logger.Fatal(serve(l, logger))
}
