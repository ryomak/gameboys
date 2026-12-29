package game

import (
	"strconv"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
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

var finalStory = [...]string{
	"塔の奥で、星の水晶が歌いだす。\n町の合成所で生まれた、\n新しい仲間の産声だ。",
	"ちりん。\n手の中で、初めて鈴が鳴った。",
	"もとの水晶のすぐそばで、\n鈴の中の小さなかけらが、\n産声に合わせてふるえている。",
	"ヨミ「この音を聞かせたかったんだ。\n　さあ、町に帰ろう。\n　あの子の名前を聞きに行こう」",
	"塔の入り口で、トワが手をふる。\n「先生、おかえりなさい！」\n「……ただいま、トワ」",
}

const farewellTitle = "おわり"

func (g *Game) storyPages() []string {
	if g.partTwo {
		return finalStory[:]
	}
	return endingStory[:]
}

func (g *Game) farewellPage() int {
	return len(g.storyPages()) + 1
}

func (g *Game) endingPages() int {
	return g.farewellPage() + 1
}

func (g *Game) startEnding() {
	g.endingPage = 0
	g.scene = endingScene
}

func (g *Game) updateEnding(in Input) bool {
	if !in.Confirm {
		return false
	}
	if g.endingPage < g.farewellPage() {
		g.endingPage++
		return true
	}
	if !g.partTwo && in.Menu {
		g.partTwo = true
		g.walker = field.Start()
		g.scene = walkScene
	} else {
		g.returnToTitle()
	}
	return true
}

// returnToTitle は、遊んだ状態をすべて捨ててタイトルに戻る。セーブは残る。
// 絵は作り直すと時間がかかるので、残す。titleFrames は、次の乱数の種が前と重なりにくいよう、続きから数える。
func (g *Game) returnToTitle() {
	*g = Game{art: g.art, looks: g.looks, titleFrames: g.titleFrames, backup: g.backup}
	g.openTitle()
}

func (g *Game) drawEnding(c *canvas.Canvas) {
	story := g.storyPages()
	switch g.endingPage {
	case len(story):
		g.drawJourney(c)
	case g.farewellPage():
		g.drawFarewell(c, farewellTitle)
	default:
		g.drawStoryPage(c, story[g.endingPage])
	}
}

func (g *Game) drawStoryPage(c *canvas.Canvas, story string) {
	g.drawCompanions(c)
	messageBox.Draw(c, &font.Font, messageBox.Pages(&font.Font, story)[0])
}

func (g *Game) drawJourney(c *canvas.Canvas) {
	c.Clear(colorSky)
	statusBox.Draw(c, &font.Font, g.journey())
}

func (g *Game) drawFarewell(c *canvas.Canvas, title string) {
	g.drawCompanions(c)
	font.Font.Draw(c, title, (canvas.Width-font.Font.Width(title))/2, 2, colorOutline)
	messageBox.Draw(c, &font.Font, g.farewellLines())
}

func (g *Game) farewellLines() []string {
	if g.partTwo {
		return []string{"AかSTARTで、タイトルに戻る"}
	}
	return []string{"STARTで、第二部に進む", "Aで、タイトルに戻る"}
}

// journey は、冒険の記録の画面に出す行を返す。
func (g *Game) journey() []string {
	team := "王者に勝った仲間"
	if g.partTwo {
		team = "ヨミに勝った仲間"
	}
	lines := []string{
		"冒険の記録",
		"見つけた種類　" + g.discovered(),
		"試した合成　" + g.fusionCount(),
		g.purse(),
		team,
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
	c.DrawImage(&g.art.endingHero, (canvas.Width-canvas.TileSize)/2, heroY)
}
