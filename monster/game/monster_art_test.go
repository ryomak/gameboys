package game

import (
	"bytes"
	"slices"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
)

// 基準は docs/monster-art.md にある。
func TestEveryMonsterFollowsTheArtStandard(t *testing.T) {
	const minColors = 12
	g := New(noBackup{})
	for _, s := range allSpecies {
		img := g.pictureOf(s, battle.Enemy)
		size := pictureSize
		if slices.Contains(battle.TowerSpecies[:], s) {
			size = 48
		}
		if img.Width != size || img.Height != size {
			t.Errorf("%s: the picture is %dx%d", s.Name, img.Width, img.Height)
			continue
		}
		colors := map[[3]uint8]bool{}
		left, right, top, bottom := size, -1, size, -1
		for i, c := range img.Pix {
			if c == colorNone {
				continue
			}
			rgb := Palette[c]
			colors[[3]uint8{rgb[0] >> 3, rgb[1] >> 3, rgb[2] >> 3}] = true
			x, y := i%size, i/size
			left, right, top, bottom = min(left, x), max(right, x), min(top, y), max(bottom, y)
		}
		if len(colors) < minColors {
			t.Errorf("%s: %d colors, want at least %d", s.Name, len(colors), minColors)
		}
		if left < 1 || right > size-2 || top < 1 || bottom != size-2 {
			t.Errorf("%s: x %d-%d, y %d-%d does not keep the margins", s.Name, left, right, top, bottom)
		}
	}
}

func TestEveryMonsterHasItsOwnShape(t *testing.T) {
	g := New(noBackup{})
	seen := map[string]string{}
	for _, s := range allSpecies {
		shape := make([]byte, 0, pictureSize*pictureSize)
		for _, c := range g.pictureOf(s, battle.Enemy).Pix {
			if c == colorNone {
				shape = append(shape, '.')
			} else {
				shape = append(shape, '#')
			}
		}
		if other, ok := seen[string(shape)]; ok {
			t.Errorf("%s has the same shape as %s", s.Name, other)
		}
		seen[string(shape)] = s.Name
	}
}

// 絵の置き場所は使い回すので、続けて求めても、前の種類や反対の向きの絵が残らないことを確かめる。
func TestPicturesFaceEachOtherWhateverWasShownBefore(t *testing.T) {
	g := New(noBackup{})
	for round := 0; round < 2; round++ {
		for _, s := range allSpecies {
			enemy, player := g.pictureOf(s, battle.Enemy), g.pictureOf(s, battle.Player)
			if want := New(noBackup{}).pictureOf(s, battle.Enemy); !bytes.Equal(enemy.Pix, want.Pix) {
				t.Errorf("%s: the picture depends on what was shown before", s.Name)
			}
			for i, c := range player.Pix {
				y, x := i/player.Width, i%player.Width
				if c != enemy.Pix[(y+1)*enemy.Width-1-x] {
					t.Errorf("%s: the two sides are not mirrored at (%d, %d)", s.Name, x, y)
					break
				}
			}
		}
	}
}

func TestTitleShowsEveryPartnerClearOfTheTexts(t *testing.T) {
	g := New(noBackup{})
	paintLooks(g, pictureSize)
	screen := render(g)
	if got, want := inkCount(screen, playerInk), len(battle.Starters)*pictureSize*pictureSize; got != want {
		t.Errorf("%d pixels of the pictures are visible, want %d", got, want)
	}
	for i, c := range screen {
		if y := i / canvas.Width; c == colorOutline && y >= titleTop {
			t.Fatalf("the title reaches the pictures at y = %d", y)
		}
	}
	if bottom := titleTop + pictureSize; bottom > titleMenuY {
		t.Errorf("the pictures end at %d, below the top of the box at %d", bottom, titleMenuY)
	}
}
