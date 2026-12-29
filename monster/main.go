package main

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/gba/display"
	"github.com/ryomak/gameboys/common/gba/graphics"
	"github.com/ryomak/gameboys/common/gba/input"
	"github.com/ryomak/gameboys/common/gba/screen"
	"github.com/ryomak/gameboys/common/gba/sram"
	"github.com/ryomak/gameboys/monster/game"
)

// cartridge は、カートリッジの SRAM をセーブの置き場所にする。
type cartridge struct{}

func (cartridge) Read(dst []byte, offset int)  { sram.Read(dst, offset) }
func (cartridge) Write(offset int, src []byte) { sram.Write(offset, src) }

func main() {
	for i, c := range game.Palette {
		graphics.SetMode4Palette(uint8(i), graphics.RGB(c[0], c[1], c[2]))
	}
	screen.Init()

	keys := input.NewKeyState()
	work := canvas.New()
	g := game.New(cartridge{})

	changed := true
	for {
		if changed {
			g.Draw(work)
			screen.Present(work)
		} else {
			display.WaitForVBlank()
		}

		keys.Update()
		changed = g.Update(game.Input{
			Up:      keys.IsHeld(input.KeyUp),
			Down:    keys.IsHeld(input.KeyDown),
			Left:    keys.IsHeld(input.KeyLeft),
			Right:   keys.IsHeld(input.KeyRight),
			Confirm: keys.IsPressed(input.KeyA) || keys.IsPressed(input.KeyStart),
			Cancel:  keys.IsPressed(input.KeyB),
			Menu:    keys.IsPressed(input.KeyStart),
		})
	}
}
