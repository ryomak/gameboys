package main

import (
	"context"
	"slices"
	"sync"

	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
	"github.com/ryomak/gameboys/story/protocol"
)

// teller は、届いた依頼に答え、読んでいる間に続きを先に作る。
//
// ゲームが待つ依頼は同時に1つなので、覚えておくのも最後の依頼だけにする。
// 別の依頼が届いたら、前の依頼と、選ばれなかった続きを取り消す。
type teller struct {
	author   author
	prefetch bool

	mu   sync.Mutex
	last *turn
}

// turn は1つの依頼と、その応答の続き。
type turn struct {
	request message.Request
	key     string
	state   engine.State // 依頼の時点の状態
	usage   *usage
	ctx     context.Context
	cancel  context.CancelFunc
	reply   func() ([]byte, error) // 何度呼んでも、作るのは1回だけ

	drafted *draft            // この依頼を先に作っていたもの。なければ nil
	next    map[string]*draft // 続きの先読み。鍵は keyOf
}

// draft は先読み。done が閉じた後に body を読む。
type draft struct {
	state  engine.State
	cancel context.CancelFunc
	done   chan struct{}
	body   message.Body
}

func newTeller(a author, prefetch bool) *teller {
	return &teller{author: a, prefetch: prefetch}
}

// respond は依頼に答える。直前と同じ依頼が送り直されたときは、作り直さずに同じ応答を返す。
// ゲームは応答が届くまで送り直すので、そのたびに API を呼ぶと料金が重なる。
func (t *teller) respond(ctx context.Context, m protocol.Message) ([]byte, error) {
	r, err := message.DecodeRequest(m)
	if err != nil {
		return nil, err
	}
	key, err := keyOf(r)
	if err != nil {
		return nil, err
	}
	return t.begin(ctx, r, key).reply()
}

// keyOf は、番号のほかがすべて同じ依頼で等しくなる値を返す。
func keyOf(r message.Request) (string, error) {
	r.Number = 0
	frame, err := message.EncodeRequest(r)
	return string(frame), err
}

// begin は r を最後の依頼にする。前の依頼のうち、r に使えない生成は取り消す。
// 直前と同じ依頼なら、何も変えずにその turn を返す。
func (t *teller) begin(ctx context.Context, r message.Request, key string) *turn {
	t.mu.Lock()
	defer t.mu.Unlock()
	last := t.last
	if last != nil && last.request.Number == r.Number && last.key == key {
		return last
	}

	now := &turn{request: r, key: key, usage: &usage{play: r.Play}}
	now.ctx, now.cancel = context.WithCancel(ctx)
	if last != nil {
		if last.request.Play == r.Play {
			now.usage = last.usage
		}
		now.drafted = last.next[key]
		last.cancel()
		for _, d := range last.next {
			if d != now.drafted {
				d.cancel()
			}
		}
	}
	if d := now.drafted; d != nil {
		now.state = d.state
		context.AfterFunc(now.ctx, d.cancel)
	} else {
		now.state = stateOf(r)
	}
	now.reply = sync.OnceValues(func() ([]byte, error) {
		body := t.write(now)
		if scene, ok := body.(message.Scene); ok && t.prefetch {
			if err := t.readAhead(now, scene); err != nil {
				t.author.logger.Printf("先読みできません: %v", err)
			}
		}
		return message.EncodeReply(message.Reply{Play: r.Play, Number: r.Number, Body: body})
	})
	t.last = now
	return now
}

// stateOf は、先読みにない依頼から状態を組み立てる。
// 依頼には直前より前の選択がないので、傷の数で変わる結末の先読みは外れることがある。外れても、選択後に作り直す。
func stateOf(r message.Request) engine.State {
	var journey []engine.Event
	for _, summary := range r.Events {
		journey = append(journey, engine.Event{Scene: summary})
	}
	if len(journey) > 0 {
		journey[len(journey)-1].Choice = r.Last
	}
	return engine.Resume(r.Stage, r.Health, r.Trust, r.Items, journey)
}

// write は、先読みがあればその完成を待って使い、なければ作る。
// 先読みが失敗していたら、待ち時間の上限の残りで作り直す。
func (t *teller) write(now *turn) message.Body {
	ctx, cancel := context.WithTimeout(now.ctx, t.author.timeout)
	defer cancel()
	if d := now.drafted; d != nil {
		<-d.done
		if _, failed := d.body.(message.Failure); !failed || ctx.Err() != nil {
			return d.body
		}
	}
	return t.author.write(ctx, now.request, false, now.usage)
}

// readAhead は、scene の選択肢それぞれの続きを、応答を遅らせずに作り始める。
func (t *teller) readAhead(now *turn, scene message.Scene) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.last != now {
		return nil
	}
	events := append(slices.Clone(now.request.Events), scene.Summary)
	now.next = map[string]*draft{}
	for i := range scene.Choices {
		state, err := now.state.Choose(scene.Scene, i)
		if err != nil {
			return err
		}
		r := message.NextRequest(now.request.Play, state, events)
		key, err := keyOf(r)
		if err != nil {
			return err
		}
		if now.next[key] != nil {
			continue
		}
		// 選ばれた後は次の依頼が引き継ぐので、now.ctx とは別に取り消す。
		ctx, cancel := context.WithCancel(context.WithoutCancel(now.ctx))
		d := &draft{state: state, cancel: cancel, done: make(chan struct{})}
		now.next[key] = d
		go func() {
			defer close(d.done)
			d.body = t.author.write(ctx, r, true, now.usage)
		}()
	}
	return nil
}
