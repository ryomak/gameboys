package main

import (
	"fmt"
	"sync"
)

// usage は、1プレイで終わった生成の合計。使わなかった先読みも含む。
type usage struct {
	play uint32

	mu           sync.Mutex
	calls, ahead int
	inputTokens  int64
	outputTokens int64
	unknown      int // 応答を受け取る前にやめたので、トークン数が分からない生成
}

// add は1回の生成を足し、ここまでの合計をログの1行で返す。
func (u *usage) add(out output, ahead, unknown bool) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls++
	if ahead {
		u.ahead++
	}
	if unknown {
		u.unknown++
	}
	u.inputTokens += out.inputTokens
	u.outputTokens += out.outputTokens
	return fmt.Sprintf("利用 プレイ=%d 呼び出し=%d 先読み=%d 入力トークン=%d 出力トークン=%d トークン不明=%d",
		u.play, u.calls, u.ahead, u.inputTokens, u.outputTokens, u.unknown)
}
