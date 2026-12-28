//go:build tinygo

package main

import (
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/input"
	"github.com/ryomak/gameboys/common/gba/memory"
	"github.com/ryomak/gameboys/common/gba/screen"
	"github.com/ryomak/gameboys/story/play"
)

func main() {
	memory.EnableFastROM()
	graphics.InitMode4Palette()
	loadBackgroundPalettes()
	screen.Init()

	keys := input.NewKeyState()
	game := play.Game{}
	view := newRenderer()
	view.show(game.View())
	for {
		display.WaitForVBlank()
		keys.Update()
		next, changed, err := game.Update(play.Input{
			Up:    keys.IsPressed(input.KeyUp),
			Down:  keys.IsPressed(input.KeyDown),
			A:     keys.IsPressed(input.KeyA),
			B:     keys.IsPressed(input.KeyB),
			Start: keys.IsPressed(input.KeyStart),
		})
		if err != nil {
			view.show(play.View{Screen: play.ScreenText, Heading: "エラー", Lines: []string{"物語を続けられません。", "電源を入れ直してください。"}})
			return
		}
		game = next
		if changed {
			view.show(game.View())
		}
	}
}
