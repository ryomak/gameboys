// Package remote は、補助プログラムに場面と結末を頼む物語の出どころ。
//
// 通信の相手は Port で受け取るので、ハードウェアに依存しない。
// 時間は Update に渡すフレーム数で数える。
package remote

import (
	"errors"

	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
	"github.com/ryomak/gameboys/story/protocol"
)

const (
	// WaitFrames は1つの依頼を待つ上限（約70秒）。storyd の -timeout の初期値（1分）より長くし、
	// 時間切れの通知が先に届くようにする。
	WaitFrames = 70 * 60

	// LostFrames は、合図がこれだけ途絶えたら、つながっていないとみなす長さ（約2秒）。
	// bridge.lua がつなぎ直す間隔（60フレーム）より長くする。
	LostFrames = 120

	// ResendFrames は送り直す間隔（約5秒）。途中で切断されると、依頼か応答が失われることがある。
	// storyd は同じ依頼を作り直さないので、料金は重ならない。
	ResendFrames = 300
)

var (
	ErrDisconnected = errors.New("remote: 補助プログラムにつながっていない")
	ErrWaitLimit    = errors.New("remote: 待ち時間の上限を超えた")
	ErrUnusable     = errors.New("remote: 使えない応答が届いた")
)

// Port は、補助プログラムとの間でバイト列を受け渡す口。どの関数も待たずに戻る。
type Port struct {
	Alive   func() bool // 前に呼んでから、つながっている合図があったか
	CanSend func() bool
	Send    func(data []byte)
	Receive func() []byte
}

// Client は補助プログラムとのやり取り。同時に待つ依頼は1つだけ。
type Client struct {
	port    Port
	decoder protocol.Decoder
	clock   uint32 // 始めてからのフレーム数
	silent  int    // 合図が途絶えているフレーム数

	// いまの依頼。reply と err がどちらも空の間は、応答を待っている。
	request     message.Request
	frame       []byte // nil なら依頼はない
	waited      int
	untilResend int
	reply       message.Body
	err         error
}

// New は、port でやり取りする Client を返す。
func New(port Port) *Client {
	return &Client{port: port}
}

// Update は、前に呼んでから frames フレームたった分だけ通信を進める。
// 待っていない間も毎フレーム呼ぶ。遅れて届いた応答を捨て、接続の有無を調べ続けるため。
func (c *Client) Update(frames int) {
	c.clock += uint32(frames)
	alive := c.port.Alive()
	if alive {
		c.silent = 0
	} else {
		c.silent = min(c.silent+frames, LostFrames)
	}

	c.receive()
	if !c.waiting() {
		return
	}
	c.waited += frames
	c.untilResend -= frames
	switch {
	case c.silent >= LostFrames:
		c.err = ErrDisconnected
	case c.waited >= WaitFrames:
		c.err = ErrWaitLimit
	case alive && c.untilResend <= 0 && c.port.CanSend():
		c.port.Send(c.frame)
		c.untilResend = ResendFrames
	}
}

func (c *Client) waiting() bool { return c.frame != nil && c.reply == nil && c.err == nil }

// receive は届いた応答を読み、いまの依頼への応答だけを残す。
func (c *Client) receive() {
	c.decoder.Write(c.port.Receive())
	for {
		m, err := c.decoder.Next()
		if errors.Is(err, protocol.ErrTruncated) {
			return
		}
		// 壊れたデータは、どの依頼への応答か分からないので捨てる。必要なら送り直しで届く。
		if err != nil || !c.waiting() || m.Number != c.request.Number {
			continue
		}
		reply, err := message.DecodeReply(m)
		if err != nil {
			c.err = err
			continue
		}
		if reply.Play == c.request.Play {
			c.reply = reply.Body
		}
	}
}

// ask は、前の依頼を忘れて r を新しい依頼にする。番号はここで付ける。
func (c *Client) ask(r message.Request) {
	// 時刻を番号にすると、エミュレータの状態保存から選び直したときも、前の選択への応答と区別できる。
	r.Number = c.clock
	c.request, c.frame, c.reply, c.err = r, nil, nil, nil
	c.waited, c.untilResend = 0, 0
	if c.silent >= LostFrames {
		c.err = ErrDisconnected
		return
	}
	c.frame, c.err = message.EncodeRequest(r)
}

// Begin は新しいプレイの物語を返す。前のプレイの依頼への応答は、以後すべて捨てる。
func (c *Client) Begin() *Story {
	c.frame = nil
	return &Story{client: c, play: c.clock}
}

// Story は1回のプレイの物語。場面や結末が届くまでは engine.ErrPending を返す。
// ほかのエラーを返した後は、このプレイでは使わない。
type Story struct {
	client *Client
	play   uint32
	asked  int      // 最後に頼んだ場面番号
	events []string // 終えた場面の要約
}

var _ engine.Source = (*Story)(nil)

// Scene は s の次に見せる場面を返す。初めて求められたときに補助プログラムへ頼む。
func (s *Story) Scene(state engine.State) (engine.Scene, error) {
	body, err := s.fetch(state, state.SceneNumber(), "")
	if err != nil {
		return engine.Scene{}, err
	}
	scene, ok := body.(message.Scene)
	if !ok {
		return engine.Scene{}, ErrUnusable
	}
	return scene.Scene, nil
}

// Ending は、終わった物語の結末を返す。
func (s *Story) Ending(state engine.State) (builtin.Ending, error) {
	kind, ok := state.Ending()
	if !ok {
		return builtin.Ending{}, builtin.ErrUnfinished
	}
	body, err := s.fetch(state, message.EndingScene, kind)
	if err != nil {
		return builtin.Ending{}, err
	}
	ending, ok := body.(message.Ending)
	if !ok {
		return builtin.Ending{}, ErrUnusable
	}
	return builtin.Ending(ending), nil
}

func (s *Story) fetch(state engine.State, number int, ending engine.Ending) (message.Body, error) {
	c := s.client
	if s.asked != number {
		if scene, ok := c.reply.(message.Scene); ok && s.asked != 0 {
			s.events = append(s.events, scene.Summary)
		}
		s.asked = number
		r := message.Request{
			Play: s.play, Stage: state.Stage(), Scene: number,
			Health: state.Health(), Trust: state.Trust(), Items: state.Items(),
			Events: s.events, Ending: ending,
		}
		if journey := state.Journey(); len(journey) > 0 {
			r.Last = journey[len(journey)-1].Choice
		}
		c.ask(r)
	}
	switch {
	case c.err != nil:
		return nil, c.err
	case c.reply == nil:
		return nil, engine.ErrPending
	}
	return c.reply, nil
}
