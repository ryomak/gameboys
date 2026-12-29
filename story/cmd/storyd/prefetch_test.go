package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
)

// call は、代わりの API に届いた1回の呼び出し。answer に送るまで答えない。
type call struct {
	input    requestInput
	answer   chan string
	canceled <-chan struct{}
}

func (c call) choice() string {
	if c.input.Last == nil {
		return ""
	}
	return c.input.Last.Text
}

// startDirector は、答える時機と内容をテストが決める API を立てる。
func startDirector(t *testing.T) <-chan call {
	t.Helper()
	calls := make(chan call, 100)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct{ Content []struct{ Text string } }
		}
		c := call{answer: make(chan string, 1), canceled: r.Context().Done()}
		// 取り消しとテストの終わりには、読んでいる途中で通信が切れる。
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			return
		}
		if err := json.Unmarshal([]byte(body.Messages[0].Content[0].Text), &c.input); err != nil {
			t.Error(err)
			return
		}
		calls <- c
		select {
		case text := <-c.answer:
			w.Header().Set("Content-Type", "application/json")
			if text == "" {
				w.WriteHeader(http.StatusBadRequest)
				text = `{"type":"error","error":{"type":"invalid_request_error","message":"失敗"}}`
			}
			io.WriteString(w, text)
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() {
		server.CloseClientConnections()
		server.Close()
	})
	t.Setenv("ANTHROPIC_BASE_URL", server.URL)
	return calls
}

// tell は、どの依頼への答えかが本文で分かる場面か結末を返す。
func (c call) tell() {
	text := fmt.Sprintf("%sの後。体力%d", c.choice(), c.input.State.Health)
	if c.input.Ending != "" {
		c.answer <- apiMessage("end_turn", fmt.Sprintf(`{"name":"結末","text":%q}`, text))
		return
	}
	c.answer <- apiMessage("end_turn", strings.Replace(validScene, "霧が晴れた。", text, 1))
}

func (c call) fail() { c.answer <- "" }

func take(t *testing.T, calls <-chan call, n int) map[string]call {
	t.Helper()
	got := map[string]call{}
	for range n {
		select {
		case c := <-calls:
			got[c.choice()] = c
		case <-time.After(3 * time.Second):
			t.Fatalf("API の呼び出しが %d 回しか届かない, want %d", len(got), n)
		}
	}
	return got
}

func noMoreCalls(t *testing.T, calls <-chan call) {
	t.Helper()
	select {
	case c := <-calls:
		t.Errorf("余分に API を呼んだ: %+v", c.input)
	case <-time.After(100 * time.Millisecond):
	}
}

func waitCanceled(t *testing.T, c call) {
	t.Helper()
	select {
	case <-c.canceled:
	case <-time.After(3 * time.Second):
		t.Errorf("取り消されない: %q", c.choice())
	}
}

func waitLog(t *testing.T, logs *syncBuffer, part string, count int) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); strings.Count(logs.String(), part) < count; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("ログに %q が %d 回出ない: %s", part, count, logs)
		}
	}
}

// player は、ゲームと同じ計算で状態を進めながら依頼を送る。
type player struct {
	conn    *client
	state   engine.State
	request message.Request
	scene   message.Scene
}

func newPlayer(conn *client, play uint32) *player {
	state := engine.New(testStage)
	r := message.NextRequest(play, state, nil)
	r.Number = 1
	return &player{conn: conn, state: state, request: r}
}

func (p *player) choose(t *testing.T, pick int) {
	t.Helper()
	state, err := p.state.Choose(p.scene.Scene, pick)
	if err != nil {
		t.Fatal(err)
	}
	r := message.NextRequest(p.request.Play, state, append(p.request.Events, p.scene.Summary))
	r.Number = p.request.Number + 1
	p.state, p.request = state, r
	send(t, p.conn, r)
}

func (p *player) receiveScene(t *testing.T) string {
	t.Helper()
	reply := receive(t, p.conn)
	scene, ok := reply.Body.(message.Scene)
	if !ok || reply.Number != p.request.Number {
		t.Fatalf("場面が届かない: %+v", reply)
	}
	p.scene = scene
	return scene.Text
}

// open は最初の場面まで進め、始まった3つの先読みを返す。
func open(t *testing.T, p *player, calls <-chan call) map[string]call {
	t.Helper()
	send(t, p.conn, p.request)
	take(t, calls, 1)[""].tell()
	p.receiveScene(t)
	return take(t, calls, 3)
}

// wantAfterFirst は、最初の場面で選択肢を選んだ後に届くはずの本文。
var wantAfterFirst = []struct{ choice, text string }{
	{"様子を見る", "様子を見るの後。体力7"},
	{"飛びこむ", "飛びこむの後。体力5"},
	{"歌いだす", "歌いだすの後。体力7"},
}

func TestPrefetchedSceneMatchesChoice(t *testing.T) {
	for pick, want := range wantAfterFirst {
		t.Run(want.choice, func(t *testing.T) {
			calls := startDirector(t)
			addr, logs := start(t)
			p := newPlayer(dial(t, addr), 1)
			for _, c := range open(t, p, calls) {
				c.tell()
			}
			waitLog(t, logs, "先読み=true", 3)

			p.choose(t, pick)
			if got := p.receiveScene(t); got != want.text {
				t.Errorf("got %q, want %q", got, want.text)
			}
			for _, c := range take(t, calls, 3) {
				if c.input.Scene != 3 {
					t.Errorf("次の場面の先読みではない: %+v", c.input)
				}
			}
			noMoreCalls(t, calls)
		})
	}
}

func TestChoiceJoinsGenerationInProgressAndCancelsOthers(t *testing.T) {
	calls := startDirector(t)
	addr, _ := start(t)
	p := newPlayer(dial(t, addr), 1)
	drafts := open(t, p, calls)

	p.choose(t, 1)
	waitCanceled(t, drafts["様子を見る"])
	waitCanceled(t, drafts["歌いだす"])
	noMoreCalls(t, calls)
	drafts["飛びこむ"].tell()
	if got := p.receiveScene(t); got != wantAfterFirst[1].text {
		t.Errorf("got %q", got)
	}
}

func TestFailedPrefetchFallsBackToGeneration(t *testing.T) {
	calls := startDirector(t)
	addr, logs := start(t)
	p := newPlayer(dial(t, addr), 1)
	for _, c := range open(t, p, calls) {
		c.fail()
	}
	waitLog(t, logs, "結果=失敗", 3)
	noMoreCalls(t, calls)

	p.choose(t, 0)
	take(t, calls, 1)["様子を見る"].tell()
	if got := p.receiveScene(t); got != wantAfterFirst[0].text {
		t.Errorf("got %q", got)
	}

	for _, c := range take(t, calls, 3) {
		c.fail()
	}
	waitLog(t, logs, "結果=失敗", 6)
	p.choose(t, 0)
	take(t, calls, 1)["様子を見る"].fail()
	if got := receive(t, p.conn); got.Number != p.request.Number || got.Body != message.FailureUnavailable {
		t.Errorf("got %+v, want 失敗の通知", got)
	}
}

func TestNewPlayCancelsPreviousPlay(t *testing.T) {
	calls := startDirector(t)
	addr, _ := start(t)
	conn := dial(t, addr)
	for play := range uint32(5) {
		drafts := open(t, newPlayer(conn, play), calls)
		next := newPlayer(conn, play+100)
		send(t, conn, next.request)
		for _, c := range drafts {
			waitCanceled(t, c)
		}
		// 最初の場面を待つ間に遊び直した場合。取り消した依頼への応答は、ゲームが捨てる。
		waiting := take(t, calls, 1)[""]
		send(t, conn, newPlayer(conn, play+200).request)
		waitCanceled(t, waiting)
		if got := receive(t, conn); got.Play != play+100 {
			t.Fatalf("got %+v", got)
		}
		take(t, calls, 1)[""].tell()
		if got := receive(t, conn); got.Play != play+200 {
			t.Fatalf("got %+v", got)
		}
		take(t, calls, 3)
	}
}

func TestLastChoicePrefetchesEnding(t *testing.T) {
	calls := startDirector(t)
	addr, logs := start(t)
	p := newPlayer(dial(t, addr), 1)
	drafts := open(t, p, calls)
	for p.request.Scene < engine.SceneCount {
		// 体力を減らす選択を重ね、傷の数が効く結末にする。
		p.choose(t, 1-p.request.Scene%2)
		drafts[p.request.Last.Text].tell()
		p.receiveScene(t)
		drafts = take(t, calls, 3)
	}
	for _, c := range drafts {
		if c.input.Ending == "" {
			t.Errorf("結末の依頼ではない: %+v", c.input)
		}
		c.tell()
	}
	waitLog(t, logs, "場面=11", 3)

	p.choose(t, 0)
	if _, ok := receive(t, p.conn).Body.(message.Ending); !ok {
		t.Error("結末が届かない")
	}
	noMoreCalls(t, calls)
}

func TestPrefetchStartsFromPlayInProgress(t *testing.T) {
	calls := startDirector(t)
	addr, logs := start(t)
	p := newPlayer(dial(t, addr), 1)
	p.request.Scene, p.request.Health, p.request.Items = 3, 4, []string{"燭台"}
	p.request.Events = []string{"一つ目。", "二つ目。"}
	p.request.Last = engine.Choice{Text: "進む"}
	send(t, p.conn, p.request)
	take(t, calls, 1)["進む"].tell()
	p.receiveScene(t)

	got := take(t, calls, 3)["飛びこむ"]
	if got.input.Scene != 4 || got.input.State.Health != 2 || fmt.Sprint(got.input.State.Items) != "[燭台 銀の鍵]" ||
		len(got.input.Events) != 3 {
		t.Errorf("渡した内容 %+v: %s", got.input, logs)
	}
}

func TestPrefetchOffCallsModelOncePerRequest(t *testing.T) {
	calls := startDirector(t)
	addr, _ := start(t, "-prefetch=false")
	p := newPlayer(dial(t, addr), 1)
	send(t, p.conn, p.request)
	take(t, calls, 1)[""].tell()
	p.receiveScene(t)
	noMoreCalls(t, calls)
	p.choose(t, 2)
	take(t, calls, 1)["歌いだす"].tell()
	p.receiveScene(t)
	noMoreCalls(t, calls)
}

func TestUsageIncludesUnusedGenerations(t *testing.T) {
	calls := startDirector(t)
	addr, logs := start(t)
	p := newPlayer(dial(t, addr), 1)
	drafts := open(t, p, calls)
	drafts["様子を見る"].tell()
	drafts["飛びこむ"].tell()
	waitLog(t, logs, "先読み=true", 2)
	p.choose(t, 0)
	p.receiveScene(t)

	// 1件1234と567トークンの生成が3回終わり、1回は取り消されてトークン数が分からない。
	waitLog(t, logs, "利用", 4)
	want := regexp.MustCompile(`利用 プレイ=1 呼び出し=4 先読み=3 入力トークン=3702 出力トークン=1701 トークン不明=1\n`)
	if !want.MatchString(logs.String()) {
		t.Errorf("使わなかった分を含む合計がログにない: %s", logs)
	}
}

func TestUsageLinesFollowTotals(t *testing.T) {
	logs := &syncBuffer{}
	logger := newLogger(logs, "")
	a := author{newFake(0, []string{fakeOK}, logger), time.Minute, logger}
	u := &usage{play: 1}
	const calls = 200
	var writes sync.WaitGroup
	for range calls {
		writes.Go(func() { a.write(t.Context(), firstScene(1), true, u) })
	}
	writes.Wait()

	lines := regexp.MustCompile(`利用 プレイ=1 呼び出し=(\d+)`).FindAllStringSubmatch(logs.String(), -1)
	if len(lines) != calls {
		t.Fatalf("利用の行が %d 行, want %d", len(lines), calls)
	}
	for i, line := range lines {
		if line[1] != strconv.Itoa(i+1) {
			t.Fatalf("%d 行目の合計が %s", i+1, line[1])
		}
	}
}
