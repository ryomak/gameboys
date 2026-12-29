package game

import (
	"image"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
)

// besideWidth は、能力の画面で絵の横の文章に使える幅。右の余白は、文章枠と同じ6画素。
var besideWidth = statusBox.X + statusBox.Width - 6 - besideX

// 絵にも画面にも使わない色番号。絵が見えている範囲を、画面から数えるために使う。
const playerInk, enemyInk = 200, 201

// paintLooks は、全種類の絵を、1色で塗りつぶした size 四方の絵に替える。戦っている相手の種類だけ enemyInk にする。
func paintLooks(g *Game, size int) {
	for i := range g.looks {
		ink := uint8(playerInk)
		if g.fight != nil && g.looks[i].species == g.fight.battle.Parties[battle.Enemy].Current().Species {
			ink = enemyInk
		}
		g.looks[i].drawing = drawing{
			width: size, height: size,
			colors: &symbolColors{'x': ink},
			dots:   strings.Repeat("x", size*size),
		}
	}
	g.pictures = [2]picture{}
}

func inkCount(screen [canvas.Width * canvas.Height]uint8, ink uint8) int {
	count := 0
	for _, color := range screen {
		if color == ink {
			count++
		}
	}
	return count
}

// battleWithFourMoves は、技を4つ持つ2匹の手持ちで野生と戦い、両者の絵を size 四方で塗りつぶした状態を返す。
func battleWithFourMoves(t *testing.T, size int) *Game {
	t.Helper()
	lesson := battle.Hidaneko.Learnset[0]
	four, ok := battle.NewMonster(&battle.Hidaneko, 50).Learn(lesson.Move)
	if !ok {
		t.Fatal("could not learn the fourth move")
	}
	g := newBattle(t, battle.NewMonster(&battle.Tsuchikoron, 50), four, four)
	paintLooks(g, size)
	return g
}

func TestLargestPicturesAreFullyVisibleInBattle(t *testing.T) {
	message := battleWithFourMoves(t, pictureSize)
	message.fight.say("a")
	threeMoves := newBattle(t, battle.NewMonster(&battle.Watapoko, 5), battle.NewMonster(&battle.Hidaneko, 5))
	paintLooks(threeMoves, pictureSize)
	choose(t, threeMoves, commandFight)
	fourMoves, items := battleWithFourMoves(t, pictureSize), battleWithFourMoves(t, pictureSize)
	choose(t, fourMoves, commandFight)
	choose(t, items, commandItem)
	for name, g := range map[string]*Game{
		"message": message, "command": battleWithFourMoves(t, pictureSize),
		"three moves": threeMoves, "four moves": fourMoves, "items": items,
	} {
		screen := render(g)
		for _, ink := range []uint8{playerInk, enemyInk} {
			if got := inkCount(screen, ink); got != pictureSize*pictureSize {
				t.Errorf("%s: %d pixels of picture %d are visible, want all %d", name, got, ink, pictureSize*pictureSize)
			}
		}
	}
}

// 絵と枠は描く順に上へ載るので、見えている画素だけでは、先に描いた枠に絵が重なっても分からない。
// 描く順番に左右されないよう、置き場所の矩形どうしで確かめる。
func TestPicturesAndFramesDoNotOverlapInBattle(t *testing.T) {
	rect := func(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }
	frame := func(b text.Box) image.Rectangle { return rect(b.X, b.Y, b.Width, b.Height) }
	player, enemy := standings[battle.Player], standings[battle.Enemy]
	type place struct {
		name string
		area image.Rectangle
	}
	combatants := []place{
		{"player picture", rect(player.x, player.y, pictureSize, pictureSize)},
		{"enemy picture", rect(enemy.x, enemy.y, pictureSize, pictureSize)},
		{"player panel", rect(player.panelX, player.panelY, panelWidth, panelHeight)},
		{"enemy panel", rect(enemy.panelX, enemy.panelY, panelWidth, panelHeight)},
	}
	frames := []place{
		{"message", frame(messageBox)}, {"prompt", frame(promptBox)},
		{"command", frame(commandBox)}, {"four moves", frame(fourMoves)},
	}
	screen := image.Rect(0, 0, canvas.Width, canvas.Height)
	for i, a := range combatants {
		if !a.area.In(screen) {
			t.Errorf("%s %v is off the screen", a.name, a.area)
		}
		for _, b := range append(combatants[i+1:len(combatants):len(combatants)], frames...) {
			if a.area.Overlaps(b.area) {
				t.Errorf("%s %v overlaps %s %v", a.name, a.area, b.name, b.area)
			}
		}
	}
}

func TestSmallPicturesStandOnTheGroundInTheMiddleOfTheirPlace(t *testing.T) {
	const size = 48
	screen := render(battleWithFourMoves(t, size))
	for side, ink := range [2]uint8{battle.Player: playerInk, battle.Enemy: enemyInk} {
		at := standings[side]
		left, bottom := at.x+(pictureSize-size)/2, at.y+pictureSize
		for _, corner := range [][2]int{{left, bottom - size}, {left + size - 1, bottom - 1}} {
			if got := screen[corner[1]*canvas.Width+corner[0]]; got != ink {
				t.Errorf("side %d: color %d at %v, want the picture", side, got, corner)
			}
		}
		if got := inkCount(screen, ink); got != size*size {
			t.Errorf("side %d: %d pixels are visible", side, got)
		}
		if got := screen[bottom*canvas.Width+at.x+pictureSize/2]; got != colorTuft {
			t.Errorf("side %d: color %d under the feet, want the ground", side, got)
		}
	}
}

func TestNothingSticksOutOfTheListsInBattle(t *testing.T) {
	target, change, replacement, forget := battleWithFourMoves(t, pictureSize), battleWithFourMoves(t, pictureSize),
		battleWithFourMoves(t, pictureSize), battleWithFourMoves(t, pictureSize)
	choose(t, target, commandItem)
	choose(t, target, 0)
	choose(t, change, commandSwitch)
	replacement.fight.open(chooseReplacement)
	forget.fight.lessons = []lesson{{move: battle.Hidaneko.Learnset[1].Move}}
	forget.fight.open(chooseForget)
	for want, g := range map[choice]*Game{
		chooseTarget: target, chooseSwitch: change, chooseReplacement: replacement, chooseForget: forget,
	} {
		if g.fight.choice != want {
			t.Fatalf("choice = %d, want %d", g.fight.choice, want)
		}
		for i, color := range render(g) {
			x, y := i%canvas.Width, i/canvas.Width
			inList := x >= partyBox.X && x < partyBox.X+partyBox.Width && y >= partyBox.Y && y < partyBox.Y+partyBox.Height
			inMessage := x >= messageBox.X && x < messageBox.X+messageBox.Width && y >= messageBox.Y && y < messageBox.Y+messageBox.Height
			if !inList && !inMessage && color != colorSky && color != colorGrass {
				t.Fatalf("choice %d: color %d sticks out at (%d, %d)", want, color, x, y)
			}
		}
	}
}

func TestLargestPictureAndLongestTextsDoNotOverlapInStatus(t *testing.T) {
	g := newWalk(t)
	paintLooks(g, pictureSize)
	for _, s := range allSpecies {
		m := battle.NewMonster(s, battle.MaxLevel)
		m.Stats = battle.Stats{MaxHP: 999, Attack: 999, Defense: 999, Speed: 999}
		m.Moves = append(m.Moves[:3:3], s.Learnset[0].Move)
		c := canvas.New()
		g.drawStatus(c, m)
		if got := inkCount(c.Pix, playerInk); got != pictureSize*pictureSize {
			t.Errorf("%s: %d pixels of the picture are visible", s.Name, got)
		}
		for _, line := range moveLines(m.Moves) {
			if right := pictureX + font.Font.Width(line); right > statusBox.X+statusBox.Width-6 {
				t.Errorf("%q ends at %d", line, right)
			}
		}
	}
}

func TestFourLargestPicturesFitInTheEnding(t *testing.T) {
	g := newWalk(t)
	m := battle.NewMonster(&battle.Hidaneko, 5)
	g.roster.Party = []battle.Monster{m, m, m, m}
	paintLooks(g, pictureSize)
	g.scene = endingScene
	for _, page := range []int{0, g.farewellPage()} {
		g.endingPage = page
		screen := render(g)
		for y := 0; y < canvas.Height; y++ {
			row := screen[y*canvas.Width : (y+1)*canvas.Width]
			if row[0] == playerInk || row[canvas.Width-1] == playerInk {
				t.Fatalf("page %d: a picture reaches the side of the screen", page)
			}
		}
		// 4匹は隙間なく並ぶので、文字や枠が載らなければ、見える画素は1つの長方形になる。
		if got := inkCount(screen, playerInk); got%pictureSize != 0 || got <= 3*pictureSize*pictureSize {
			t.Errorf("page %d: %d pixels of the pictures are visible", page, got)
		}
	}
}

func TestTitleAndPartnerMessagesFitOnePage(t *testing.T) {
	messages := []string{brokenSaveText, versionSaveText, keptSaveText}
	for _, s := range battle.Starters {
		messages = append(messages, s.Description, partnerConfirmation(s))
	}
	for _, message := range messages {
		if pages := messageBox.Pages(&font.Font, message); len(pages) != 1 {
			t.Errorf("%q takes %d pages, only the first is displayed", message, len(pages))
		}
	}
}
