//go:build tinygo

package main

import (
	"errors"

	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/story/mailbox"
	"github.com/ryomak/gameboys/story/protocol"
	"github.com/ryomak/gameboys/story/roundtrip"
)

const (
	message       = "こんにちは。ゲームボーイアドバンスから、物語の世界へ。"
	messageNumber = 1

	// 返事が来ないまま接続が切れたときに、送り直すまでのフレーム数（約3秒）
	resendFrames = 180
)

var (
	colorWaiting = graphics.ColorBlue
	colorSuccess = graphics.ColorGreen
	colorFailure = graphics.ColorRed
)

func main() {
	display.SetMode(display.Mode3)
	display.EnableLayers(display.EnableBG2)
	graphics.ClearScreen(colorWaiting)

	frame, err := protocol.Encode(messageNumber, []byte(message))
	if err != nil {
		graphics.ClearScreen(colorFailure)
		return
	}

	mailbox.Init()
	var decoder protocol.Decoder
	wait := 0
	for {
		display.WaitForVBlank()

		if mailbox.CanSend() {
			if wait == 0 {
				mailbox.Send(frame)
				wait = resendFrames
			}
			wait--
		}

		decoder.Write(mailbox.Receive())
		reply, err := decoder.Next()
		if errors.Is(err, protocol.ErrTruncated) {
			continue
		}
		if err == nil && isExpected(reply) {
			graphics.ClearScreen(colorSuccess)
			break
		}
		graphics.ClearScreen(colorFailure)
	}

	for {
		display.WaitForVBlank()
	}
}

func isExpected(reply protocol.Message) bool {
	return reply.Number == messageNumber && string(reply.Payload) == roundtrip.Reply(message)
}
