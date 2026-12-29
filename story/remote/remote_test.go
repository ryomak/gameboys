package remote_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/story/background"
	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
	"github.com/ryomak/gameboys/story/protocol"
	"github.com/ryomak/gameboys/story/remote"
)

// helper は、Lua と補助プログラムの代わり。
type helper struct {
	t         *testing.T
	connected bool
	requests  []message.Request
	inbox     []byte
}

func (h *helper) port() remote.Port {
	return remote.Port{
		Alive:   func() bool { return h.connected },
		CanSend: func() bool { return true },
		Send: func(data []byte) {
			m, _, err := protocol.Decode(data)
			if err != nil {
				h.t.Fatal(err)
			}
			r, err := message.DecodeRequest(m)
			if err != nil {
				h.t.Fatal(err)
			}
			h.requests = append(h.requests, r)
		},
		Receive: func() []byte {
			data := h.inbox
			h.inbox = nil
			return data
		},
	}
}

func (h *helper) last() message.Request {
	h.t.Helper()
	if len(h.requests) == 0 {
		h.t.Fatal("依頼が届いていない")
	}
	return h.requests[len(h.requests)-1]
}

func (h *helper) reply(r message.Request, body message.Body) {
	h.t.Helper()
	frame, err := message.EncodeReply(message.Reply{Play: r.Play, Number: r.Number, Body: body})
	if err != nil {
		h.t.Fatal(err)
	}
	h.inbox = append(h.inbox, frame...)
}

func scene(name string) message.Scene {
	return message.Scene{
		Scene: engine.Scene{
			Text: name,
			Choices: []engine.Choice{
				{Text: "見る", Effect: engine.Effect{Health: -1, Gain: "鍵"}},
				{Text: "走る", Effect: engine.Effect{Trust: 1}},
				{Text: "話す"},
			},
			Background: background.MansionHall,
		},
		Summary: name + "の要約",
	}
}

func connect(t *testing.T) (*helper, *remote.Client) {
	t.Helper()
	h := &helper{t: t, connected: true}
	c := remote.New(h.port())
	c.Update(1)
	return h, c
}

func mustPend(t *testing.T, s *remote.Story, state engine.State) {
	t.Helper()
	if got, err := s.Scene(state); !errors.Is(err, engine.ErrPending) {
		t.Fatalf("Scene = %+v, %v, want ErrPending", got, err)
	}
}

func mustFail(t *testing.T, s *remote.Story, state engine.State) {
	t.Helper()
	if got, err := s.Scene(state); err == nil || errors.Is(err, engine.ErrPending) {
		t.Fatalf("Scene = %+v, %v, want 失敗", got, err)
	}
}

func newState() engine.State { return engine.New(builtin.Stages()[0]) }

func TestStoryRunsFromFirstSceneToEnding(t *testing.T) {
	for _, stage := range builtin.Stages() {
		h, c := connect(t)
		s := c.Begin()
		state := engine.New(stage)
		var events []string
		for n := 1; n <= engine.SceneCount; n++ {
			mustPend(t, s, state)
			c.Update(1)
			r := h.last()
			if r.Scene != n || r.Stage != stage || r.Health != state.Health() || r.Trust != state.Trust() ||
				!slices.Equal(r.Items, state.Items()) || !slices.Equal(r.Events, events) || r.Ending != "" {
				t.Fatalf("%d 場面目の依頼 %+v", n, r)
			}
			if n > 1 && r.Last.Text != "見る" {
				t.Fatalf("直前の選択 %+v", r.Last)
			}
			body := scene("場面" + string(rune('A'+n)))
			h.reply(r, body)
			c.Update(1)
			for range 2 { // 何度求めても同じ場面を返す
				got, err := s.Scene(state)
				if err != nil || got.Text != body.Text || !slices.Equal(got.Choices, body.Choices) {
					t.Fatalf("Scene = %+v, %v", got, err)
				}
			}
			events = append(events, body.Summary)
			var err error
			if state, err = state.Choose(body.Scene, 0); err != nil {
				t.Fatal(err)
			}
		}

		if _, err := s.Ending(state); !errors.Is(err, engine.ErrPending) {
			t.Fatalf("Ending: %v, want ErrPending", err)
		}
		c.Update(1)
		r := h.last()
		if want, _ := state.Ending(); r.Scene != message.EndingScene || r.Ending != want || !slices.Equal(r.Events, events) {
			t.Fatalf("結末の依頼 %+v", r)
		}
		h.reply(r, message.Ending{Name: "夜明け", Text: "おわり"})
		c.Update(1)
		if got, err := s.Ending(state); err != nil || got.Name != "夜明け" || got.Text != "おわり" {
			t.Fatalf("Ending = %+v, %v", got, err)
		}
	}
}

func TestDisconnectedFailsWithoutWaitingForLimit(t *testing.T) {
	h := &helper{t: t}
	c := remote.New(h.port())
	c.Update(remote.LostFrames)
	mustFail(t, c.Begin(), newState())
	if len(h.requests) != 0 {
		t.Errorf("つながっていないのに依頼した: %+v", h.requests)
	}
}

func TestDisconnectWhileWaiting(t *testing.T) {
	h, c := connect(t)
	s := c.Begin()
	mustPend(t, s, newState())
	c.Update(1)
	h.connected = false
	c.Update(remote.LostFrames - 1)
	mustPend(t, s, newState())
	c.Update(1)
	mustFail(t, s, newState())
}

// 途中で切れて応答を失っても、つなぎ直せば同じ依頼を送り直して続けられる。
func TestResendsSameRequestAfterReconnect(t *testing.T) {
	h, c := connect(t)
	s := c.Begin()
	mustPend(t, s, newState())
	c.Update(1)
	first := h.last()
	h.connected = false
	c.Update(remote.LostFrames - 1)
	h.connected = true
	for range remote.ResendFrames {
		c.Update(1)
	}
	if len(h.requests) != 2 || h.last().Number != first.Number || h.last().Play != first.Play {
		t.Fatalf("送り直した依頼 %+v, 最初は %+v", h.requests, first)
	}
	h.reply(h.last(), scene("場面"))
	c.Update(1)
	if _, err := s.Scene(newState()); err != nil {
		t.Fatal(err)
	}
}

func TestWaitLimitCountsFramesAndDropsLateReply(t *testing.T) {
	h, c := connect(t)
	s := c.Begin()
	mustPend(t, s, newState())
	c.Update(remote.WaitFrames - 1)
	mustPend(t, s, newState())
	c.Update(1)
	mustFail(t, s, newState())

	h.reply(h.last(), scene("遅れた場面"))
	c.Update(1)
	mustFail(t, s, newState())
}

func TestUnusableReplyFails(t *testing.T) {
	malformed := func(h *helper, r message.Request) {
		frame, err := protocol.Encode(r.Number, []byte("場面ではない"))
		if err != nil {
			t.Fatal(err)
		}
		h.inbox = frame
	}
	for name, answer := range map[string]func(*helper, message.Request){
		"失敗の通知":     func(h *helper, r message.Request) { h.reply(r, message.FailureInvalid) },
		"検証を通らない応答": malformed,
		"場面の代わりに結末": func(h *helper, r message.Request) { h.reply(r, message.Ending{Name: "名前", Text: "文章"}) },
	} {
		t.Run(name, func(t *testing.T) {
			h, c := connect(t)
			s := c.Begin()
			mustPend(t, s, newState())
			c.Update(1)
			answer(h, h.last())
			c.Update(1)
			mustFail(t, s, newState())
		})
	}
}

// 壊れたデータは誰への応答か分からないので捨て、続く正しい応答を使う。
func TestSkipsCorruptData(t *testing.T) {
	h, c := connect(t)
	s := c.Begin()
	mustPend(t, s, newState())
	c.Update(1)
	h.reply(h.last(), scene("壊れた場面"))
	h.inbox[len(h.inbox)-1] ^= 1
	h.reply(h.last(), scene("正しい場面"))
	c.Update(1)
	if got, err := s.Scene(newState()); err != nil || !strings.Contains(got.Text, "正しい") {
		t.Fatalf("Scene = %+v, %v", got, err)
	}
}

func TestDropsRepliesToOtherRequests(t *testing.T) {
	h, c := connect(t)
	old := c.Begin()
	mustPend(t, old, newState())
	c.Update(1)
	oldRequest := h.last()

	s := c.Begin()
	mustPend(t, s, newState())
	c.Update(1)
	r := h.last()
	if r.Play == oldRequest.Play || r.Number == oldRequest.Number {
		t.Fatalf("前のプレイと区別できない: %+v, %+v", r, oldRequest)
	}
	h.reply(oldRequest, scene("前の場面"))
	otherPlay, otherNumber := r, r
	otherPlay.Play++
	otherNumber.Number++
	h.reply(otherPlay, scene("別のプレイ"))
	h.reply(otherNumber, scene("別の番号"))
	c.Update(1)
	mustPend(t, s, newState())

	h.reply(r, scene("いまの場面"))
	c.Update(1)
	h.reply(oldRequest, scene("前の場面"))
	c.Update(1)
	if got, err := s.Scene(newState()); err != nil || got.Text != "いまの場面" {
		t.Fatalf("Scene = %+v, %v", got, err)
	}
}
