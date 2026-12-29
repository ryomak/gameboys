package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
)

// endingStory は、エンディングの文章。1つを1ページに収める。
var endingStory = [...]string{
	"王者トワに勝った！\n新しい王者の誕生だ！",
	"町に帰ると、みんなが\n大きな拍手でむかえてくれた。",
	"ナギも、シダも、ルリも、\n自分のことのように喜んでいる。",
	"小さな町から始まった旅は、\nたくさんの出会いをくれた。",
	"いっしょに歩いた仲間たちと、\n冒険は、これからも続いていく。",
}

// エンディングは、endingStory、冒険の記録、終わりの画面の順に進む。
const (
	journeyPage   = len(endingStory)
	farewellPage  = journeyPage + 1
	endingPages   = farewellPage + 1
	farewellTitle = "おわり"
)

func (g *Game) startEnding() {
	g.endingPage = 0
	g.scene = endingScene
}

func (g *Game) updateEnding(in Input) bool {
	if !in.Confirm {
		return false
	}
	g.endingPage++
	if g.endingPage == endingPages {
		g.returnToTitle()
	}
	return true
}

// returnToTitle は、遊んだ状態をすべて捨ててタイトルに戻る。
// 絵は作り直すと時間がかかるので、残す。titleFrames は、次の乱数の種が前と重なりにくいよう、続きから数える。
func (g *Game) returnToTitle() {
	*g = Game{art: g.art, looks: g.looks, titleFrames: g.titleFrames}
}

func (g *Game) drawEnding(c *canvas.Canvas) {
	switch g.endingPage {
	case journeyPage:
		c.Clear(colorSky)
		statusBox.Draw(c, &font.Font, g.journey())
	case farewellPage:
		g.drawCompanions(c)
		font.Font.Draw(c, farewellTitle, (canvas.Width-font.Font.Width(farewellTitle))/2, 2, colorOutline)
		messageBox.Draw(c, &font.Font, []string{"遊んでくれて、ありがとう！", "Aで、タイトルに戻る"})
	default:
		g.drawCompanions(c)
		messageBox.Draw(c, &font.Font, messageBox.Pages(&font.Font, endingStory[g.endingPage])[0])
	}
}

// journey は、冒険の記録の画面に出す行を返す。
func (g *Game) journey() []string {
	lines := []string{
		"冒険の記録",
		"見つけた種類　" + g.discovered(),
		"試した合成　" + g.fusionCount(),
		g.purse(),
		"王者に勝った仲間",
	}
	for _, m := range g.roster.Party {
		lines = append(lines, "　"+nameAndElement(m.Species)+"Lv"+strconv.Itoa(m.Level))
	}
	return lines
}

// drawCompanions は、手持ちの全員と主人公が草原に並んだ絵を、画面いっぱいに描く。
func (g *Game) drawCompanions(c *canvas.Canvas) {
	// pitch は、64x64 の絵が4匹並んでも画面に収まる間隔。隣どうしは、絵の端が少し重なる。
	const pitch, top, heroY = 58, 16, 82
	drawMeadow(c)
	x := (canvas.Width - pictureSize - (len(g.roster.Party)-1)*pitch) / 2
	for _, m := range g.roster.Party {
		drawStanding(c, g.pictureOf(m.Species, battle.Player), x, top)
		x += pitch
	}
	hero := endingHeroDrawing().image()
	c.DrawImage(&hero, (canvas.Width-canvas.TileSize)/2, heroY)
}

// 仲間の絵とメッセージ枠の間は20画素しかないため、ここでは小さい立ち絵を使う。
func endingHeroDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			's': colorSkin,
			'h': colorHair,
			'u': colorShirt,
			'y': colorHat,
			'k': colorOutline,
		},
		dots: "" +
			"................" +
			".....kkkkkk....." +
			"....kyyyyyyk...." +
			"...kyyyyyyyyk..." +
			"...kyyyyyyyyk..." +
			".kkkkkkkkkkkkkk." +
			"...khsssssshk..." +
			"...kskssssksk..." +
			"...kskssssksk..." +
			"....kssssssk...." +
			"...kuuuuuuuuk..." +
			"..kskuuuuuuksk.." +
			"..kkkuuuuuukkk.." +
			"....kuukkuuk...." +
			"....kttkkttk...." +
			".....kk..kk.....",
	}
}
