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
		newLook(&battle.Akarimushi, akarimushiDrawing()),
		newLook(&battle.Kasagaeru, kasagaeruDrawing()),
		newLook(&battle.Soramonga, soramongaDrawing()),
		newLook(&battle.Nehorimogu, nehorimoguDrawing()),
		newLook(&battle.Nemuridake, nemuridakeDrawing()),
		newLook(&battle.Hiuchigame, hiuchigameDrawing()),
		newLook(&battle.Tsuyuimori, tsuyuimoriDrawing()),
		newLook(&battle.Kodamamori, kodamamoriDrawing()),
		newLook(&battle.Kirayadori, kirayadoriDrawing()),
		newLook(&battle.Kokedaruma, kokedarumaDrawing()),
		newLook(&battle.Mokuhitsuji, mokuhitsujiDrawing()),
		newLook(&battle.Sunafukuro, sunafukuroDrawing()),
		newLook(&battle.Yugedanuki, yugedanukiDrawing()),
		newLook(&battle.Hanajishi, hanajishiDrawing()),
		newLook(&battle.Dokiwani, dokiwaniDrawing()),
		newLook(&battle.Nijitobi, nijitobiDrawing()),
		newLook(&battle.Okakujira, okakujiraDrawing()),
		newLook(&battle.Noroshika, noroshikaDrawing()),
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

// shadedColors は、陰影の付いたモンスターの絵で共通に使う、文字ごとの色番号を返す。
func shadedColors() *symbolColors {
	return &symbolColors{
		'a': colorRedLine,
		'b': colorRedDark,
		'c': colorRedMid,
		'd': colorRedLight,
		'e': colorRedShine,

		'f': colorYellowLine,
		'g': colorYellowDark,
		'h': colorYellowMid,
		'i': colorYellowLight,
		'j': colorYellowShine,

		'k': colorCreamLine,
		'l': colorCreamDark,
		'm': colorCreamMid,
		'n': colorCreamLight,
		'o': colorCreamShine,

		'p': colorBlueLine,
		'q': colorBlueDark,
		'r': colorBlueMid,
		's': colorBlueLight,
		't': colorBlueShine,

		'u': colorAquaLine,
		'v': colorAquaDark,
		'w': colorAquaMid,
		'x': colorAquaLight,
		'y': colorAquaShine,

		'A': colorGreenLine,
		'B': colorGreenDark,
		'C': colorGreenMid,
		'D': colorGreenLight,
		'E': colorGreenShine,

		'F': colorBrownLine,
		'G': colorBrownDark,
		'H': colorBrownMid,
		'I': colorBrownLight,
		'J': colorBrownShine,

		'K': colorPinkLine,
		'L': colorPinkDark,
		'M': colorPinkMid,
		'N': colorPinkLight,
		'O': colorPinkShine,
	}
}

// pictureSize は、モンスターの絵を置く場所の幅と高さ。絵はこれより大きくしない。
const pictureSize = 64

// drawStanding は、左上が (x, y) の絵の場所に、下端の中央をそろえて img を描く。
func drawStanding(c *canvas.Canvas, img *canvas.Image, x, y int) {
	c.DrawImage(img, x+(pictureSize-img.Width)/2, y+pictureSize-img.Height)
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
