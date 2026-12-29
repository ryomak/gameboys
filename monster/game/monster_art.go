package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
)

// look は、1種のモンスターの絵。side で引く。向かい合うよう、味方の側は左右を返す。
type look struct {
	species *battle.Species
	images  [2]canvas.Image
}

func newLooks() []look {
	return []look{
		newLook(&battle.Hidaneko, hidanekoDrawing()),
		newLook(&battle.Shizukurage, shizukurageDrawing()),
		newLook(&battle.Tsutamaru, tsutamaruDrawing()),
		newLook(&battle.Soyosuzume, soyosuzumeDrawing()),
		newLook(&battle.Tsuchikoron, tsuchikoronDrawing()),
		newLook(&battle.Watapoko, watapokoDrawing()),
		newLook(&battle.Mokuhitsuji, mokuhitsujiDrawing()),
		newLook(&battle.Sunafukuro, sunafukuroDrawing()),
	}
}

// newLook は、左を向いた絵 d から、両側の絵を作る。
func newLook(s *battle.Species, d drawing) look {
	left := d.image()
	return look{species: s, images: [2]canvas.Image{
		battle.Player: mirrored(left),
		battle.Enemy:  left,
	}}
}

// pictureOf は、side の側に出す s の絵を返す。
func (g *Game) pictureOf(s *battle.Species, side battle.Side) *canvas.Image {
	for i := range g.looks {
		if g.looks[i].species == s {
			return &g.looks[i].images[side]
		}
	}
	panic("絵のないモンスター: " + s.Name)
}
