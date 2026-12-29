package main

import (
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"
)

const (
	modeClaude    = "claude"
	modeFake      = "fake"
	modeRoundtrip = "roundtrip"

	keyVariable  = "ANTHROPIC_API_KEY"
	defaultModel = "claude-opus-5-6"
)

type config struct {
	port    uint16
	mode    string
	model   string
	effort  string
	timeout time.Duration
	key     string

	prefetch bool

	fakeDelay   time.Duration
	fakeResults []string
}

func parseConfig(args []string, getenv func(string) string) (config, error) {
	flags := flag.NewFlagSet("storyd", flag.ContinueOnError)
	port := flags.Uint("port", 8765, "待ち受けるポート番号。変えるときは story/bridge/bridge.lua の PORT も同じ値にする")
	mode := flags.String("mode", modeClaude, "動作モード。claude は Claude API で物語を作る。fake は料金のかからない偽物で答える。roundtrip は受け取った文章に決まった語を付けて返す")
	model := flags.String("model", defaultModel, "claude モードで呼ぶモデル名")
	effort := flags.String("effort", "low", "claude モードで考える深さ（low、medium、high など）。対応していないモデルでは空にする")
	timeout := flags.Duration("timeout", time.Minute, "1つの依頼の待ち時間の上限。自動の再試行も含む")
	prefetch := flags.Bool("prefetch", true, "場面を返した後、3つの選択肢の続きを先に作る。待ち時間が短くなり、呼び出しは約3倍になる")
	fakeDelay := flags.Duration("fake-delay", 0, "fake モードで答えるまでの時間")
	fakeResults := flags.String("fake-results", fakeOK, "fake モードの結果をカンマ区切りで並べる。先読みを含む生成ごとに順に使い、最後のものを繰り返す。種類は "+strings.Join(fakeKinds, "、"))
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}

	c := config{
		port: uint16(*port), mode: *mode, model: *model, effort: *effort, timeout: *timeout,
		key:       strings.TrimSpace(getenv(keyVariable)),
		prefetch:  *prefetch,
		fakeDelay: *fakeDelay, fakeResults: strings.Split(*fakeResults, ","),
	}
	switch {
	case *port > 65535:
		return config{}, fmt.Errorf("ポート番号が範囲外です: %d", *port)
	case c.timeout <= 0:
		return config{}, fmt.Errorf("-timeout は 0 より長くしてください: %v", c.timeout)
	case c.model == "":
		return config{}, errors.New("-model が空です")
	}
	switch c.mode {
	case modeClaude:
		if c.key == "" {
			return config{}, fmt.Errorf("環境変数 %s に Claude の API キーを設定してください。キーなしで試すときは -mode fake を付けます", keyVariable)
		}
	case modeFake:
		return c, checkFakeResults(c.fakeResults)
	case modeRoundtrip:
	default:
		return config{}, fmt.Errorf("未対応のモードです: %q", c.mode)
	}
	return c, nil
}
