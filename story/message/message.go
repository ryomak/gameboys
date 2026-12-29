// Package message は、ゲームと storyd が受け渡す依頼と応答の内容を、protocol の本文として読み書きする。
//
// 書くときも読むときも同じ検証を通す。範囲外の値は丸めずに拒み、理由をエラーで返す。
// 並びと上限は docs/messages.md にある。
package message

import (
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/protocol"
)

// EndingScene は、結末を求める依頼の場面番号。
const EndingScene = engine.SceneCount + 1

// Request は、次の場面か結末の依頼。
type Request struct {
	Play   uint32 // プレイの識別。遊び始めるたびに変え、前のプレイへの応答と区別する
	Number uint32 // 依頼番号。protocol の番号として送る
	Stage  engine.Stage
	Scene  int // 求める場面の番号。1 から数え、EndingScene なら結末

	Health int32
	Trust  int32
	Items  []string

	Events []string      // 終えた場面の要約。最初の場面から順に、Scene-1 個
	Last   engine.Choice // 直前の選択。最初の場面ではゼロ値

	Ending engine.Ending // engine が決めた結末の種類。結末の依頼でだけ要り、場面の依頼では空
}

// NextRequest は、state の次の場面か、終わっていれば結末を求める依頼を返す。events は終えた場面の要約。
// ゲームと storyd の先読みが同じ依頼を作れるよう、どちらもこれを使う。Number は呼び出し側が付ける。
func NextRequest(play uint32, state engine.State, events []string) Request {
	r := Request{
		Play: play, Stage: state.Stage(), Scene: state.SceneNumber(),
		Health: state.Health(), Trust: state.Trust(), Items: state.Items(), Events: events,
	}
	if kind, ok := state.Ending(); ok {
		r.Scene, r.Ending = EndingScene, kind
	}
	if journey := state.Journey(); len(journey) > 0 {
		r.Last = journey[len(journey)-1].Choice
	}
	return r
}

// Reply は依頼への応答。Play と Number は依頼と同じ値にする。
type Reply struct {
	Play   uint32
	Number uint32
	Body   Body
}

// Body は応答の中身。Scene、Ending、Failure のどれか。
type Body interface {
	// Validate は、上限や一覧から外れた値があれば、その場所と理由を返す。
	Validate() error

	kind() byte
	appendTo(data []byte) []byte
}

// Scene は場面の応答。
type Scene struct {
	engine.Scene
	Summary string // 直前の選択の結果と、この場面の出来事の要約。以後の依頼の Events に入れる
}

// Ending は結末の応答。
type Ending struct {
	Name string
	Text string
}

// Failure は、場面も結末も返せないことの通知。
type Failure uint8

const (
	FailureTimeout     Failure = iota + 1 // 時間内に作れなかった
	FailureUnavailable                    // 作る手段を使えない
	FailureInvalid                        // 作った内容を使えない。拒否、途中切れ、形式の不一致、検証の失敗
)

// 本文の先頭に置く種類。
const (
	kindRequest byte = iota + 1
	kindScene
	kindEnding
	kindFailure
)

// EncodeRequest は、検証した依頼を protocol の1件分のバイト列にする。
func EncodeRequest(r Request) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	data := appendUint32([]byte{kindRequest}, r.Play)
	data = appendText(data, r.Stage.Name)
	data = appendText(data, r.Stage.Description)
	data = append(data, byte(r.Scene), byte(r.Health), byte(r.Trust))
	data = appendTexts(data, r.Items)
	data = appendTexts(data, r.Events)
	data = appendChoice(data, r.Last)
	data = append(data, endingNumber(r.Ending))
	return protocol.Encode(r.Number, data)
}

// DecodeRequest は m から依頼を読む。検証を通らなければエラーを返す。
func DecodeRequest(m protocol.Message) (Request, error) {
	in := reader{rest: m.Payload}
	if in.byte() != kindRequest {
		return Request{}, ErrMalformed
	}
	r := Request{
		Play:   in.uint32(),
		Number: m.Number,
		Stage:  engine.Stage{Name: in.text(), Description: in.text()},
		Scene:  int(in.byte()),
		Health: in.int8(),
		Trust:  in.int8(),
		Items:  in.texts(),
		Events: in.texts(),
		Last:   in.choice(),
	}
	ending, known := endingOf(in.byte())
	r.Ending = ending
	if !in.done() || !known {
		return Request{}, ErrMalformed
	}
	if err := r.Validate(); err != nil {
		return Request{}, err
	}
	return r, nil
}

// EncodeReply は、検証した応答を protocol の1件分のバイト列にする。
func EncodeReply(r Reply) ([]byte, error) {
	if err := r.Body.Validate(); err != nil {
		return nil, err
	}
	return protocol.Encode(r.Number, r.Body.appendTo(appendUint32([]byte{r.Body.kind()}, r.Play)))
}

// DecodeReply は m から応答を読む。検証を通らなければエラーを返す。
func DecodeReply(m protocol.Message) (Reply, error) {
	in := reader{rest: m.Payload}
	kind := in.byte()
	r := Reply{Play: in.uint32(), Number: m.Number}
	switch kind {
	case kindScene:
		r.Body = in.scene()
	case kindEnding:
		r.Body = Ending{Name: in.text(), Text: in.text()}
	case kindFailure:
		r.Body = Failure(in.byte())
	default:
		return Reply{}, ErrMalformed
	}
	if !in.done() {
		return Reply{}, ErrMalformed
	}
	if err := r.Body.Validate(); err != nil {
		return Reply{}, err
	}
	return r, nil
}

func (Scene) kind() byte   { return kindScene }
func (Ending) kind() byte  { return kindEnding }
func (Failure) kind() byte { return kindFailure }

func (s Scene) appendTo(data []byte) []byte {
	data = appendText(data, s.Text)
	data = append(data, byte(len(s.Choices)))
	for _, c := range s.Choices {
		data = appendChoice(data, c)
	}
	data = append(data, byte(s.Background))
	return appendText(data, s.Summary)
}

func (e Ending) appendTo(data []byte) []byte {
	return appendText(appendText(data, e.Name), e.Text)
}

func (f Failure) appendTo(data []byte) []byte { return append(data, byte(f)) }
