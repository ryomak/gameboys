package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/message"
)

// 偽物の結果の種類。
const (
	fakeOK        = "ok"        // 有効な場面か結末
	fakeError     = "error"     // API のエラー
	fakeTimeout   = "timeout"   // 待ち時間の上限まで答えない
	fakeRefusal   = "refusal"   // 拒否
	fakeTruncated = "truncated" // 出力の上限で途中切れ
	fakeMalformed = "malformed" // 正常に終わったのに、JSON が切れている
	fakeTooLong   = "too-long"  // 本文の文字数が上限を超えている
)

var fakeKinds = []string{fakeOK, fakeError, fakeTimeout, fakeRefusal, fakeTruncated, fakeMalformed, fakeTooLong}

func checkFakeResults(results []string) error {
	for _, r := range results {
		if !slices.Contains(fakeKinds, r) {
			return fmt.Errorf("-fake-results に使えない種類です: %q（使えるのは %s）", r, strings.Join(fakeKinds, "、"))
		}
	}
	return nil
}

// fake は、API を呼ばずに決まった結果を返す。
type fake struct {
	delay   time.Duration
	results []string
	calls   atomic.Int64
	logger  *log.Logger
}

func newFake(delay time.Duration, results []string, logger *log.Logger) *fake {
	return &fake{delay: delay, results: results, logger: logger}
}

// generate の結果のトークン数は、文字数で代用する。
func (f *fake) generate(ctx context.Context, p prompt) (output, error) {
	out, err := f.pretend(ctx, p)
	if err != nil {
		return output{}, err
	}
	out.inputTokens = int64(utf8.RuneCountInString(p.system + p.user))
	out.outputTokens = int64(utf8.RuneCountInString(out.text))
	return out, nil
}

func (f *fake) pretend(ctx context.Context, p prompt) (output, error) {
	f.logger.Printf("偽物の AI に渡した内容\n--- system\n%s\n--- user\n%s\n---", p.system, p.user)
	call := int(f.calls.Add(1))
	kind := f.results[min(call, len(f.results))-1]

	select {
	case <-ctx.Done():
		return output{}, ctx.Err()
	case <-time.After(f.delay):
	}

	text := fakeText(p, "")
	switch kind {
	case fakeError:
		return output{}, errors.New("偽物の API エラー")
	case fakeTimeout:
		<-ctx.Done()
		return output{}, ctx.Err()
	case fakeRefusal:
		return output{stop: "refusal", detail: "分類=fake"}, nil
	case fakeTruncated:
		return output{text: text[:len(text)/2], stop: "max_tokens"}, nil
	case fakeMalformed:
		return output{text: text[:len(text)/2], stop: stopComplete}, nil
	case fakeTooLong:
		return output{text: fakeText(p, strings.Repeat("長", message.MaxText)), stop: stopComplete}, nil
	default:
		return output{text: text, stop: stopComplete}, nil
	}
}

// fakeText は、p が求める場面か結末の JSON を返す。どの選択の続きかが本文で分かる。extra は本文の後ろに足す。
func fakeText(p prompt, extra string) string {
	scene, before := p.scene, ""
	if p.last != "" {
		before = "「" + p.last + "」を選んだ。"
	}
	var v any
	if scene == message.EndingScene {
		v = map[string]string{"name": "偽物の夜明け", "text": before + "長い旅が終わった。これは偽物の AI が返した結末です。" + extra}
	} else {
		choice := func(text string, health, trust int32, gain string) choiceOutput {
			return choiceOutput{Text: text, Health: &health, Trust: &trust, Gain: gain}
		}
		v = sceneOutput{
			Text:       before + fmt.Sprintf("%d番目の場面。これは偽物の AI が返した本文です。\n道は三つに分かれている。", scene) + extra,
			Careful:    choice("足もとを確かめる", 1, 0, ""),
			Bold:       choice("まっすぐ走りぬける", -1, 1, ""),
			Unexpected: choice("落ちていた札を拾う", 0, -1, fmt.Sprintf("%d番の札", scene)),
			Background: (scene-1)%background.Count + 1,
			Summary:    fmt.Sprintf("%d番目の分かれ道に着いた。", scene),
		}
	}
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(data)
}
