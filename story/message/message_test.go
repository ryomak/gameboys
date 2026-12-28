package message_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
	"github.com/ryomak/gameboys/story/protocol"
)

// full は、UTF-8 で最も長い3バイトの文字を n 個並べる。
func full(n int) string { return strings.Repeat("語", n) }

func fullChoice(health, trust int32) engine.Choice {
	return engine.Choice{Text: full(message.MaxChoice), Effect: engine.Effect{
		Health: health, Trust: trust, Gain: full(message.MaxItem), Lose: full(message.MaxItem),
	}}
}

// fullRequest は、すべての項目が上限の、結末の依頼を返す。
func fullRequest() message.Request {
	r := message.Request{
		Play:   0xfedcba98,
		Number: 0x89abcdef,
		Stage:  engine.Stage{Name: full(message.MaxStageName), Description: full(message.MaxStageDescription)},
		Scene:  message.EndingScene,
		Health: engine.StatMax,
		Trust:  engine.StatMin,
		Last:   fullChoice(-engine.MaxChange, engine.MaxChange),
		Ending: engine.EndingReturn,
	}
	for i := 0; i < engine.MaxItems; i++ {
		r.Items = append(r.Items, full(message.MaxItem-1)+string(rune('０'+i)))
	}
	for i := 0; i < engine.SceneCount; i++ {
		r.Events = append(r.Events, full(message.MaxSummary-1)+string(rune('０'+i)))
	}
	return r
}

func firstRequest() message.Request {
	return message.Request{
		Play: 1, Number: 1, Scene: 1,
		Stage:  engine.Stage{Name: "古い図書館", Description: "雨あがりの夜。"},
		Health: engine.StartHealth, Trust: engine.StartTrust,
	}
}

func fullScene() message.Scene {
	last := fullChoice(1, 1)
	last.Text = full(message.MaxChoice-1) + "別"
	return message.Scene{
		Scene: engine.Scene{
			Text: full(message.MaxText),
			Choices: []engine.Choice{
				fullChoice(-engine.MaxChange, engine.MaxChange),
				fullChoice(engine.MaxChange, -engine.MaxChange),
				last,
			},
			Background: background.ID(background.Count),
		},
		Summary: full(message.MaxSummary),
	}
}

func scene() message.Scene {
	return message.Scene{
		Scene: engine.Scene{
			Text: "とびらがひらいた。\n「さあ、どこへ行こうか？」",
			Choices: []engine.Choice{
				{Text: "のぞいてみる", Effect: engine.Effect{Gain: "鍵"}},
				{Text: "かけこむ", Effect: engine.Effect{Health: -1, Trust: 1}},
				{Text: "歌をうたう", Effect: engine.Effect{Trust: 2, Lose: "GBA"}},
			},
			Background: background.MansionHall,
		},
		Summary: "図書館のとびらがひらいた。",
	}
}

func ending() message.Ending {
	return message.Ending{Name: "夜明け", Text: "朝が来た。\nあなたは本をとじた。"}
}

func open(t testing.TB, frame []byte) protocol.Message {
	t.Helper()
	m, _, err := protocol.Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestRequestRoundTrip(t *testing.T) {
	for name, want := range map[string]message.Request{"最大": fullRequest(), "最初の場面": firstRequest()} {
		t.Run(name, func(t *testing.T) {
			frame, err := message.EncodeRequest(want)
			if err != nil {
				t.Fatal(err)
			}
			m := open(t, frame)
			if m.Number != want.Number {
				t.Errorf("番号 %d, want %d", m.Number, want.Number)
			}
			got, err := message.DecodeRequest(m)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestRequestCarriesEveryEnding(t *testing.T) {
	for _, kind := range engine.Endings() {
		want := fullRequest()
		want.Ending = kind
		frame, err := message.EncodeRequest(want)
		if err != nil {
			t.Fatal(err)
		}
		got, err := message.DecodeRequest(open(t, frame))
		if err != nil || got.Ending != kind {
			t.Errorf("got %q, %v, want %q", got.Ending, err, kind)
		}
	}
}

func TestRequestEndingMatchesScene(t *testing.T) {
	missing, unknown, early := fullRequest(), fullRequest(), firstRequest()
	missing.Ending = ""
	unknown.Ending = "happy"
	early.Ending = engine.EndingBond
	for name, r := range map[string]message.Request{"種類がない": missing, "一覧にない": unknown, "場面の依頼": early} {
		if _, err := message.EncodeRequest(r); !errors.Is(err, message.ErrRange) {
			t.Errorf("%s: err = %v, want ErrRange", name, err)
		}
	}
}

func TestReplyRoundTrip(t *testing.T) {
	bodies := map[string]message.Body{
		"場面":         scene(),
		"最大の場面":      fullScene(),
		"結末":         ending(),
		"最大の結末":      message.Ending{Name: full(message.MaxEndingName), Text: full(message.MaxText)},
		"失敗: 時間切れ":   message.FailureTimeout,
		"失敗: 使えない":   message.FailureUnavailable,
		"失敗: 内容が範囲外": message.FailureInvalid,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			want := message.Reply{Play: 0xfedcba98, Number: 0x89abcdef, Body: body}
			frame, err := message.EncodeReply(want)
			if err != nil {
				t.Fatal(err)
			}
			got, err := message.DecodeReply(open(t, frame))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got  %+v\nwant %+v", got, want)
			}
		})
	}
}

// checkBody は、検証と書き出しの両方が want で拒み、理由に mention を含むことを確かめる。want が nil なら通ることを確かめる。
func checkBody(t *testing.T, body message.Body, want error, mention string) {
	t.Helper()
	_, encodeErr := message.EncodeReply(message.Reply{Body: body})
	for _, err := range []error{body.Validate(), encodeErr} {
		if !errors.Is(err, want) {
			t.Errorf("err = %v, want %v", err, want)
		} else if want != nil && !strings.Contains(err.Error(), mention) {
			t.Errorf("理由 %q に %q がない", err, mention)
		}
	}
}

// 応答の文章の項目。set は、その項目だけを s に替えた応答を返す。
var texts = []struct {
	name  string
	limit int
	lines bool // 改行を使えるか
	empty bool // 空を許すか
	set   func(s string) message.Body
}{
	{"本文", message.MaxText, true, false, func(s string) message.Body { b := scene(); b.Text = s; return b }},
	{"要約", message.MaxSummary, false, false, func(s string) message.Body { b := scene(); b.Summary = s; return b }},
	{"選択肢1の文章", message.MaxChoice, false, false, func(s string) message.Body { b := scene(); b.Choices[0].Text = s; return b }},
	{"選択肢3の文章", message.MaxChoice, false, false, func(s string) message.Body { b := scene(); b.Choices[2].Text = s; return b }},
	{"選択肢2で得る物", message.MaxItem, false, true, func(s string) message.Body { b := scene(); b.Choices[1].Effect.Gain = s; return b }},
	{"選択肢2で失う物", message.MaxItem, false, true, func(s string) message.Body { b := scene(); b.Choices[1].Effect.Lose = s; return b }},
	{"結末の名前", message.MaxEndingName, false, false, func(s string) message.Body { b := ending(); b.Name = s; return b }},
	{"結末の文章", message.MaxText, true, false, func(s string) message.Body { b := ending(); b.Text = s; return b }},
}

func TestTextLength(t *testing.T) {
	for _, tt := range texts {
		t.Run(tt.name, func(t *testing.T) {
			for _, char := range []string{"語", "a"} {
				checkBody(t, tt.set(strings.Repeat(char, tt.limit)), nil, "")
				checkBody(t, tt.set(strings.Repeat(char, tt.limit+1)), message.ErrTooLong, tt.name)
			}
			if tt.empty {
				checkBody(t, tt.set(""), nil, "")
			} else {
				checkBody(t, tt.set(""), message.ErrEmpty, tt.name)
			}
			checkBody(t, tt.set(" 　"), message.ErrEmpty, tt.name)
		})
	}
}

func TestTextCharacters(t *testing.T) {
	bad := map[string]string{
		"絵文字":          "🎮",
		"異体字セレクタ":      "\ufe0f",
		"フォントにない漢字":    "𠮷",
		"ハングル":         "한",
		"NUL":          "\x00",
		"タブ":           "\t",
		"復帰":           "\r",
		"エスケープ":        "\x1b",
		"DEL":          "\x7f",
		"C1 制御文字":      "\u0085",
		"不正な UTF-8":    "\xff",
		"途中で切れた UTF-8": "\xe3\x81",
	}
	for _, tt := range texts {
		t.Run(tt.name, func(t *testing.T) {
			for name, char := range bad {
				t.Run(name, func(t *testing.T) {
					checkBody(t, tt.set("あ"+char), message.ErrCharacter, tt.name)
				})
			}
			want := message.ErrCharacter
			if tt.lines {
				want = nil
			}
			checkBody(t, tt.set("あ\nい"), want, tt.name)
		})
	}
}

func TestChoiceCount(t *testing.T) {
	for n := 0; n <= 4; n++ {
		b := scene()
		b.Choices = append(b.Choices, engine.Choice{Text: "4つ目"})[:n]
		if n == 3 {
			checkBody(t, b, nil, "")
		} else {
			checkBody(t, b, message.ErrChoiceCount, fmt.Sprint(n))
		}
	}
}

func TestSameChoices(t *testing.T) {
	sameText, sameEffect, twoAlike := scene(), scene(), scene()
	for i := range sameText.Choices {
		sameText.Choices[i].Text = "すすむ"
		sameEffect.Choices[i].Effect = engine.Effect{Trust: 1}
	}
	twoAlike.Choices[1].Effect = twoAlike.Choices[0].Effect
	checkBody(t, sameText, message.ErrSameChoices, "文章")
	checkBody(t, sameEffect, message.ErrSameChoices, "状態変化")
	checkBody(t, twoAlike, nil, "")
}

func TestChange(t *testing.T) {
	for _, change := range []int32{engine.MaxChange, engine.MaxChange + 1, 256, 1 << 30} {
		for _, change := range []int32{change, -change} {
			want := message.ErrRange
			if -engine.MaxChange <= change && change <= engine.MaxChange {
				want = nil
			}
			health, trust := scene(), scene()
			health.Choices[1].Effect.Health = change
			trust.Choices[1].Effect.Trust = change
			checkBody(t, health, want, "選択肢2の体力の変化")
			checkBody(t, trust, want, "選択肢2の信頼の変化")
		}
	}
}

func TestBackground(t *testing.T) {
	for _, info := range background.List() {
		b := scene()
		b.Background = info.ID
		checkBody(t, b, nil, "")
	}
	for _, id := range []background.ID{-1, background.None, background.ID(background.Count + 1), 257} {
		b := scene()
		b.Background = id
		checkBody(t, b, message.ErrRange, "背景番号")
	}
}

func TestUnknownFailure(t *testing.T) {
	checkBody(t, message.Failure(0), message.ErrRange, "失敗")
	checkBody(t, message.FailureInvalid+1, message.ErrRange, "失敗")
}

func TestRequestLimits(t *testing.T) {
	tests := map[string]struct {
		change func(r *message.Request)
		want   error
	}{
		"場面番号が0":       {func(r *message.Request) { r.Scene = 0 }, message.ErrRange},
		"場面番号が結末より後":   {func(r *message.Request) { r.Scene++ }, message.ErrRange},
		"出来事が足りない":     {func(r *message.Request) { r.Events = r.Events[1:] }, message.ErrRange},
		"体力が範囲外":       {func(r *message.Request) { r.Health = engine.StatMax + 1 }, message.ErrRange},
		"信頼が範囲外":       {func(r *message.Request) { r.Trust = engine.StatMin - 1 }, message.ErrRange},
		"持ち物が多い":       {func(r *message.Request) { r.Items = append(r.Items, "鍵") }, message.ErrRange},
		"持ち物の名前が空":     {func(r *message.Request) { r.Items[0] = "" }, message.ErrEmpty},
		"出来事が長い":       {func(r *message.Request) { r.Events[9] += "語" }, message.ErrTooLong},
		"舞台の名前が長い":     {func(r *message.Request) { r.Stage.Name += "語" }, message.ErrTooLong},
		"舞台の説明が長い":     {func(r *message.Request) { r.Stage.Description += "語" }, message.ErrTooLong},
		"直前の選択がない":     {func(r *message.Request) { r.Last = engine.Choice{} }, message.ErrEmpty},
		"直前の選択の変化が範囲外": {func(r *message.Request) { r.Last.Effect.Health = 4 }, message.ErrRange},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := fullRequest()
			tt.change(&r)
			if _, err := message.EncodeRequest(r); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}

	r := firstRequest()
	r.Last = engine.Choice{Text: "選んでいない"}
	if _, err := message.EncodeRequest(r); !errors.Is(err, message.ErrRange) {
		t.Errorf("最初の場面に直前の選択がある: err = %v", err)
	}
}

// 内蔵の物語の途中からでも、続きを依頼できる。
func TestBuiltinStoriesFitInRequest(t *testing.T) {
	for _, stage := range builtin.Stages() {
		for pick := 0; pick < 3; pick++ {
			s := engine.New(stage)
			var events []string
			for !s.Finished() {
				current, err := builtin.Source{}.Scene(s)
				if err != nil {
					t.Fatal(err)
				}
				if s, err = s.Choose(current, pick); err != nil {
					t.Fatal(err)
				}
				events = append(events, "出来事")
				kind, _ := s.Ending()
				_, err = message.EncodeRequest(message.Request{
					Stage: stage, Scene: len(events) + 1, Health: s.Health(), Trust: s.Trust(),
					Items: s.Items(), Events: events, Last: current.Choices[pick], Ending: kind,
				})
				if err != nil {
					t.Errorf("%s の %d 場面目の後: %v", stage.Name, len(events), err)
				}
			}
		}
	}
}

func mustPayload(t testing.TB, frame []byte, err error) []byte {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return open(t, frame).Payload
}

func requestPayload(t testing.TB) []byte {
	t.Helper()
	frame, err := message.EncodeRequest(fullRequest())
	return mustPayload(t, frame, err)
}

func replyPayloads(t testing.TB) [][]byte {
	t.Helper()
	var all [][]byte
	for _, body := range []message.Body{scene(), ending(), message.FailureTimeout} {
		frame, err := message.EncodeReply(message.Reply{Body: body})
		all = append(all, mustPayload(t, frame, err))
	}
	return all
}

func decodeRequest(payload []byte) error {
	_, err := message.DecodeRequest(protocol.Message{Payload: payload})
	return err
}

func decodeReply(payload []byte) error {
	_, err := message.DecodeReply(protocol.Message{Payload: payload})
	return err
}

func TestDecodeRejectsBrokenPayload(t *testing.T) {
	check := func(payload []byte, decode func([]byte) error) {
		t.Helper()
		if err := decode(payload); err != nil {
			t.Fatal(err)
		}
		for n := range payload {
			if err := decode(payload[:n]); !errors.Is(err, message.ErrMalformed) {
				t.Errorf("種類 %d を %d バイトで切断: err = %v", payload[0], n, err)
			}
		}
		if err := decode(append(slices.Clone(payload), 0)); !errors.Is(err, message.ErrMalformed) {
			t.Errorf("種類 %d に余分なバイト: err = %v", payload[0], err)
		}
	}
	check(requestPayload(t), decodeRequest)
	for _, payload := range replyPayloads(t) {
		check(payload, decodeReply)
	}
}

func TestDecodeRejectsOtherKind(t *testing.T) {
	if err := decodeReply(requestPayload(t)); !errors.Is(err, message.ErrMalformed) {
		t.Errorf("依頼を応答として読んだ: err = %v", err)
	}
	for _, payload := range replyPayloads(t) {
		if err := decodeRequest(payload); !errors.Is(err, message.ErrMalformed) {
			t.Errorf("種類 %d を依頼として読んだ: err = %v", payload[0], err)
		}
	}
}

// 読む側も、書く側を通らずに届いた範囲外の応答を拒む。
func TestDecodeValidates(t *testing.T) {
	replace := func(old, with string) error {
		frame, err := message.EncodeReply(message.Reply{Body: scene()})
		payload := mustPayload(t, frame, err)
		changed := strings.Replace(string(payload), old, with, 1)
		if changed == string(payload) {
			t.Fatalf("%q がない", old)
		}
		return decodeReply([]byte(changed))
	}
	if err := replace("鍵", "\xff\xff\xff"); !errors.Is(err, message.ErrCharacter) {
		t.Errorf("不正な UTF-8: err = %v", err)
	}
	// 文章の直後の2バイトは、体力と信頼の変化
	if err := replace("かけこむ\xff\x01", "かけこむ\x80\x01"); !errors.Is(err, message.ErrRange) {
		t.Errorf("大きすぎる変化: err = %v", err)
	}
}

func FuzzDecode(f *testing.F) {
	for _, payload := range append(replyPayloads(f), requestPayload(f)) {
		f.Add(payload)
	}
	f.Fuzz(func(t *testing.T, payload []byte) {
		m := protocol.Message{Number: 1, Payload: payload}
		if r, err := message.DecodeRequest(m); err == nil {
			if _, err := message.EncodeRequest(r); err != nil {
				t.Errorf("読めた依頼を書けない: %v", err)
			}
		}
		if r, err := message.DecodeReply(m); err == nil {
			if _, err := message.EncodeReply(r); err != nil {
				t.Errorf("読めた応答を書けない: %v", err)
			}
		}
	})
}
