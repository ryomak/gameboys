package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
)

// look は、1種のモンスターの、左を向いた絵。
type look struct {
	species *battle.Species
	drawing drawing
}

// picture は、色番号に直した1匹の絵。
//
// 全種を直して持つと EWRAM に収まらないので、側ごとに最後に出した1匹だけを持ち、使い回す。
type picture struct {
	species *battle.Species
	image   canvas.Image
	buffer  []uint8
}

func newLooks() []look {
	return []look{
		{&battle.Hidaneko, hidanekoDrawing()},
		{&battle.Shizukurage, shizukurageDrawing()},
		{&battle.Tsutamaru, tsutamaruDrawing()},
		{&battle.Soyosuzume, soyosuzumeDrawing()},
		{&battle.Tsuchikoron, tsuchikoronDrawing()},
		{&battle.Watapoko, watapokoDrawing()},
		{&battle.Akarimushi, akarimushiDrawing()},
		{&battle.Kasagaeru, kasagaeruDrawing()},
		{&battle.Soramonga, soramongaDrawing()},
		{&battle.Nehorimogu, nehorimoguDrawing()},
		{&battle.Nemuridake, nemuridakeDrawing()},
		{&battle.Hiuchigame, hiuchigameDrawing()},
		{&battle.Tsuyuimori, tsuyuimoriDrawing()},
		{&battle.Kodamamori, kodamamoriDrawing()},
		{&battle.Kirayadori, kirayadoriDrawing()},
		{&battle.Kokedaruma, kokedarumaDrawing()},
		{&battle.Mokuhitsuji, mokuhitsujiDrawing()},
		{&battle.Sunafukuro, sunafukuroDrawing()},
		{&battle.Yugedanuki, yugedanukiDrawing()},
		{&battle.Hanajishi, hanajishiDrawing()},
		{&battle.Dokiwani, dokiwaniDrawing()},
		{&battle.Nijitobi, nijitobiDrawing()},
		{&battle.Okakujira, okakujiraDrawing()},
		{&battle.Noroshika, noroshikaDrawing()},
		{&battle.Hoshigitsune, hoshigitsuneDrawing()},
		{&battle.Tsukiusagi, tsukiusagiDrawing()},
		{&battle.Hoshimuri, hoshimuriDrawing()},
	}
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

		'P': colorVioletLine,
		'Q': colorVioletDark,
		'R': colorVioletMid,
		'S': colorVioletLight,
		'T': colorVioletShine,

		'U': colorStoneLine,
		'V': colorStoneDark,
		'W': colorStoneMid,
		'X': colorStoneLight,
		'Y': colorStoneShine,

		'1': colorCloudLine,
		'2': colorCloudDark,
		'3': colorCloudMid,
		'4': colorCloudLight,
		'5': colorCloudShine,
	}
}

// pictureSize は、モンスターの絵を置く場所の幅と高さ。絵はこれより大きくしない。
const pictureSize = 64

// drawStanding は、左上が (x, y) の絵の場所に、下端の中央をそろえて img を描く。
func drawStanding(c *canvas.Canvas, img *canvas.Image, x, y int) {
	c.DrawImage(img, x+(pictureSize-img.Width)/2, y+pictureSize-img.Height)
}

// pictureOf は、side の側に出す s の絵を返す。向かい合うよう、味方の側は左右を返す。
// 返した絵は、同じ側でほかの種類の絵を求めるまで使える。
func (g *Game) pictureOf(s *battle.Species, side battle.Side) *canvas.Image {
	p := &g.pictures[side]
	if p.species == s {
		return &p.image
	}
	d := g.drawingOf(s)
	if p.buffer == nil {
		p.buffer = make([]uint8, pictureSize*pictureSize)
	}
	pix := p.buffer[:d.width*d.height]
	d.decode(pix)
	p.species = s
	p.image = canvas.Image{Width: d.width, Height: d.height, Transparent: colorNone, Pix: pix}
	if side == battle.Player {
		mirror(p.image)
	}
	return &p.image
}

func (g *Game) drawingOf(s *battle.Species) drawing {
	for _, l := range g.looks {
		if l.species == s {
			return l.drawing
		}
	}
	panic("絵のないモンスター: " + s.Name)
}
