package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
)

// model は、指示に沿って文章を作る相手。
type model interface {
	generate(ctx context.Context, p prompt) (output, error)
}

// output は作られた文章と、作り終えた理由。
type output struct {
	text         string
	stop         string // API の stop_reason と同じ値
	detail       string // 拒否の分類など、終了理由の補足
	inputTokens  int64
	outputTokens int64
}

const stopComplete = "end_turn"

// author は、依頼を指示に変えて model に渡し、検証した応答にする。
type author struct {
	model   model
	timeout time.Duration
	logger  *log.Logger
}

// write は model を1回呼び、使った量を u に足す。場面も結末も作れなければ、失敗の通知を返す。
// ahead は、選ばれる前の先読みかどうか。
func (a author) write(ctx context.Context, r message.Request, ahead bool, u *usage) message.Body {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	start := time.Now()
	out, err := a.model.generate(ctx, newPrompt(r))
	elapsed := time.Since(start).Round(time.Millisecond)

	var body message.Body
	unknown := false
	switch {
	case errors.Is(err, context.Canceled):
		body, unknown = message.FailureUnavailable, true
	case errors.Is(err, context.DeadlineExceeded):
		body, unknown = message.FailureTimeout, true
	case err != nil:
		body = message.FailureUnavailable
	default:
		if body, err = interpret(r, out); err != nil {
			body = message.FailureInvalid
		}
	}

	result := "成功"
	switch {
	case errors.Is(err, context.Canceled):
		result = "取り消し"
	case err != nil:
		result = fmt.Sprintf("失敗(理由=%d): %v", body, err)
	}
	a.logger.Printf("生成 プレイ=%d 番号=%d 場面=%d 選択=%q 先読み=%t 所要時間=%v 入力トークン=%d 出力トークン=%d 応答=%s 結果=%s",
		r.Play, r.Number, r.Scene, r.Last.Text, ahead, elapsed, out.inputTokens, out.outputTokens, oneLine(out.text), result)
	a.logger.Print(u.add(out, ahead, unknown))
	return body
}

// interpret は、最後まで作られた文章だけを読み、検証を通った場面か結末を返す。
func interpret(r message.Request, out output) (message.Body, error) {
	if out.stop != stopComplete {
		return nil, fmt.Errorf("最後まで作られていません: 終了理由=%q %s", out.stop, out.detail)
	}
	read := readScene
	if r.Scene == message.EndingScene {
		read = readEnding
	}
	body, err := read([]byte(out.text))
	if err != nil {
		return nil, err
	}
	return body, body.Validate()
}

type sceneOutput struct {
	Text       string       `json:"text"`
	Careful    choiceOutput `json:"careful"`
	Bold       choiceOutput `json:"bold"`
	Unexpected choiceOutput `json:"unexpected"`
	Background int          `json:"background"`
	Summary    string       `json:"summary"`
}

// choiceOutput の数値は、項目がないことと 0 を見分けるためにポインタで読む。
type choiceOutput struct {
	Text   string `json:"text"`
	Health *int32 `json:"health"`
	Trust  *int32 `json:"trust"`
	Gain   string `json:"gain"`
	Lose   string `json:"lose"`
}

func readScene(data []byte) (message.Body, error) {
	var o sceneOutput
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("場面の形式ではありません: %w", err)
	}
	scene := message.Scene{
		Scene:   engine.Scene{Text: o.Text, Background: background.ID(o.Background)},
		Summary: o.Summary,
	}
	for i, c := range []choiceOutput{o.Careful, o.Bold, o.Unexpected} {
		if c.Health == nil || c.Trust == nil {
			return nil, errors.New("選択肢" + strconv.Itoa(i+1) + "に状態変化がありません")
		}
		scene.Choices = append(scene.Choices, engine.Choice{
			Text:   c.Text,
			Effect: engine.Effect{Health: *c.Health, Trust: *c.Trust, Gain: c.Gain, Lose: c.Lose},
		})
	}
	return scene, nil
}

func readEnding(data []byte) (message.Body, error) {
	var o struct {
		Name string `json:"name"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("結末の形式ではありません: %w", err)
	}
	return message.Ending{Name: o.Name, Text: o.Text}, nil
}

// oneLine は、ログの行が分かれないように、JSON を1行に詰める。JSON でなければ引用符で囲む。
func oneLine(text string) string {
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(text)); err != nil {
		return strconv.Quote(text)
	}
	return b.String()
}
