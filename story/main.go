//go:build tinygo

package main

import (
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/input"
	"github.com/ryomak/gameboys/common/gba/memory"
	"github.com/ryomak/gameboys/common/gba/screen"
	"github.com/ryomak/gameboys/common/gba/timer"
	"github.com/ryomak/gameboys/story/mailbox"
	"github.com/ryomak/gameboys/story/play"
	"github.com/ryomak/gameboys/story/remote"
)

func main() {
	memory.EnableFastROM()
	graphics.InitMode4Palette()
	loadBackgroundPalettes()
	screen.Init()

	mailbox.Init()
	client := remote.New(remote.Port{
		Alive:   mailbox.Alive,
		CanSend: mailbox.CanSend,
		Send:    mailbox.Send,
		Receive: mailbox.Receive,
	})

	keys := input.NewKeyState()
	game := play.New(func() play.Source { return client.Begin() })
	r := newRenderer()
	r.show(game.View())
	timer.StartFrames()
	last := timer.Frames()
	for {
		display.WaitForVBlank()
		keys.Update()
		// 描画に数フレームかかることがあるので、ループの回数では時間を数えない。
		now := timer.Frames()
		elapsed := int(now - last)
		last = now
		client.Update(elapsed)
		next, changed, err := game.Update(play.Input{
			Up:    keys.IsPressed(input.KeyUp),
			Down:  keys.IsPressed(input.KeyDown),
			A:     keys.IsPressed(input.KeyA),
			B:     keys.IsPressed(input.KeyB),
			Start: keys.IsPressed(input.KeyStart),

			Frames: elapsed,
		})
		if err != nil {
			r.show(play.View{Screen: play.ScreenText, Heading: "エラー", Lines: []string{"物語を続けられません。", "電源を入れ直してください。"}})
			return
		}
		game = next
		if changed {
			r.show(game.View())
		}
	}
}
