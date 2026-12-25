//go:build tinygo

package main

import (
	"errors"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/input"
	"github.com/ryomak/gameboys/common/gba/memory"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/story/mailbox"
	"github.com/ryomak/gameboys/story/protocol"
	"github.com/ryomak/gameboys/story/roundtrip"
)

const (
	message       = "こんにちは。ゲームボーイアドバンスから、物語の世界へ。"
	messageNumber = 1

	// 期待した返事が届くまで、送り直す間隔のフレーム数（約3秒）。
	// ROM からは接続の切断が分からないので、接続の状態によらず送り直す。
	resendFrames = 180

	sample = "「ゲームボーイアドバンスへ、ようこそ！」\n" +
		"雨あがりの夜、古い図書館のとびらが、音もなくひらいた。棚には 1,024 さつの本がならび、" +
		"どの背表紙にも GBA の3文字が光っている。\n" +
		"『この物語は、まだ終わっていない。』少女はそうつぶやくと、最初のページをめくった。\n" +
		"すると、まっ白だった紙の上に、見たことのない町の地図がうかびあがる。" +
		"港、時計とう、そして森のおくの小さな家（いえ）。" +
		"「さあ、どこへ行こうか？」と、だれかの声がした。"
)

// 文章を置く枠。FillRectMode4 が正しく塗れるよう、横の位置と幅は偶数にする。
const (
	boxX       = 8
	boxY       = 16
	boxWidth   = graphics.Mode4Width - boxX*2
	boxHeight  = graphics.Mode4Height - boxY*2
	boxPadding = 6

	lineHeight = 14
	textWidth  = boxWidth - boxPadding*2
	textRows   = (boxHeight - boxPadding*2) / lineHeight
)

// 枠の外側の色で、往復確認の状態を表す。
const (
	colorWaiting = graphics.PalBlue
	colorSuccess = graphics.PalGreen
	colorFailure = graphics.PalRed
)

func main() {
	memory.EnableFastROM()
	display.SetMode(display.Mode4 | display.EnableBG2)
	graphics.InitMode4Palette()
	// 起動直後は、表示中の面と描画先がどちらもフレーム0になっている。
	graphics.SwapBuffers()

	pages := text.Pages(text.WrapFunc(sample, textWidth, font.Width), textRows)
	page := 0
	status := uint8(colorWaiting)
	show(pages[page], status)

	trip, err := newRoundTrip()
	if err != nil {
		show(pages[page], colorFailure)
		return
	}

	keys := input.NewKeyState()
	for {
		display.WaitForVBlank()
		keys.Update()

		nextPage := page
		if keys.IsPressed(input.KeyA) {
			nextPage = (page + 1) % len(pages)
		}
		nextStatus := status
		if status != colorSuccess {
			nextStatus = trip.update(status)
		}

		if nextPage != page || nextStatus != status {
			page, status = nextPage, nextStatus
			show(pages[page], status)
		}
	}
}

// roundTrip は、storyd との往復確認の途中経過。
type roundTrip struct {
	frame   []byte
	decoder protocol.Decoder
	wait    int // 次に送り直すまでのフレーム数
}

func newRoundTrip() (*roundTrip, error) {
	frame, err := protocol.Encode(messageNumber, []byte(message))
	if err != nil {
		return nil, err
	}
	mailbox.Init()
	return &roundTrip{frame: frame}, nil
}

// update は通信を1フレーム分進め、次の状態の色を返す。返事が揃っていなければ status のまま返す。
func (t *roundTrip) update(status uint8) uint8 {
	if mailbox.CanSend() {
		if t.wait == 0 {
			mailbox.Send(t.frame)
			t.wait = resendFrames
		}
		t.wait--
	}

	t.decoder.Write(mailbox.Receive())
	reply, err := t.decoder.Next()
	switch {
	case errors.Is(err, protocol.ErrTruncated):
		return status
	case err == nil && isExpected(reply):
		return colorSuccess
	default:
		return colorFailure
	}
}

// show は1ページを裏のバッファに描いてから、表示を切り替える。
func show(lines []string, status uint8) {
	graphics.ClearMode4Screen(graphics.PalUIBG)
	graphics.FillRectMode4(0, 0, graphics.Mode4Width, boxY, status)
	graphics.FillRectMode4(0, boxY+boxHeight, graphics.Mode4Width, boxY, status)
	graphics.FillRectMode4(0, boxY, boxX, boxHeight, status)
	graphics.FillRectMode4(boxX+boxWidth, boxY, boxX, boxHeight, status)
	for i, line := range lines {
		graphics.DrawTextMode4(boxX+boxPadding, boxY+boxPadding+i*lineHeight, line, graphics.PalWhite)
	}
	display.WaitForVBlank()
	display.SetFrameBuffer(graphics.GetCurrentDrawBuffer())
	graphics.SwapBuffers()
}

func isExpected(reply protocol.Message) bool {
	return reply.Number == messageNumber && string(reply.Payload) == roundtrip.Reply(message)
}
