package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
)

const monsterSize = 48

// look は、1種のモンスターの絵。side で引く。向かい合うよう、味方の側は左右を返す。
type look struct {
	species *battle.Species
	images  [2]canvas.Image
}

func newLooks() []look {
	return []look{
		newLook(&battle.Hidaneko, hidanekoDrawing),
		newLook(&battle.Shizukurage, shizukurageDrawing),
		newLook(&battle.Tsutamaru, tsutamaruDrawing),
		newLook(&battle.Soyosuzume, soyosuzumeDrawing),
		newLook(&battle.Tsuchikoron, tsuchikoronDrawing),
		newLook(&battle.Watapoko, watapokoDrawing),
		newLook(&battle.Akarimushi, akarimushiDrawing),
		newLook(&battle.Kasagaeru, kasagaeruDrawing),
		newLook(&battle.Soramonga, soramongaDrawing),
		newLook(&battle.Nehorimogu, nehorimoguDrawing),
		newLook(&battle.Nemuridake, nemuridakeDrawing),
		newLook(&battle.Hiuchigame, hiuchigameDrawing),
		newLook(&battle.Tsuyuimori, tsuyuimoriDrawing),
		newLook(&battle.Kodamamori, kodamamoriDrawing),
		newLook(&battle.Kirayadori, kirayadoriDrawing),
		newLook(&battle.Kokedaruma, kokedarumaDrawing),
		newLook(&battle.Mokuhitsuji, mokuhitsujiDrawing),
		newLook(&battle.Sunafukuro, sunafukuroDrawing),
		newLook(&battle.Yugedanuki, yugedanukiDrawing),
		newLook(&battle.Hanajishi, hanajishiDrawing),
		newLook(&battle.Dokiwani, dokiwaniDrawing),
		newLook(&battle.Nijitobi, nijitobiDrawing),
		newLook(&battle.Okakujira, okakujiraDrawing),
		newLook(&battle.Noroshika, noroshikaDrawing),
	}
}

func newLook(s *battle.Species, drawing string) look {
	left := pixels(drawing)
	return look{species: s, images: [2]canvas.Image{
		battle.Player: monsterImage(mirrored(left, monsterSize)),
		battle.Enemy:  monsterImage(left),
	}}
}

func monsterImage(pix []uint8) canvas.Image {
	return canvas.Image{Width: monsterSize, Height: monsterSize, Transparent: colorNone, Pix: pix}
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
