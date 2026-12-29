package game

import (
	"strconv"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/save"
)

// console は、本体の代わりに Game を動かす。main.go と同じく、描き直しが要るときだけ作業用バッファに描く。
type console struct {
	g    *Game
	work *canvas.Canvas
}

func newConsole() *console {
	c := &console{g: New(&memory{}), work: canvas.New()}
	c.g.Draw(c.work)
	return c
}

func (c *console) press(in Input) {
	if c.g.Update(in) {
		c.g.Draw(c.work)
	}
}

// player は、いまの状態を見て次のキーを決め、押したキーをすべて記録する。状態は書き換えない。
type player struct {
	*console
	t      *testing.T
	inputs []Input
}

// maxInputs は、遊び終わらないときに止めるための上限。
const maxInputs = 400000

func (p *player) press(in Input) {
	p.t.Helper()
	if len(p.inputs) == maxInputs {
		p.t.Fatalf("no ending after %d inputs: scene %d at %+v, defeated %v",
			maxInputs, p.g.scene, p.g.walker.Position, p.g.defeated)
	}
	p.inputs = append(p.inputs, in)
	p.console.press(in)
}

func (p *player) tap(in Input) {
	p.t.Helper()
	p.press(in)
	p.press(release)
}

var directionInputs = [field.DirectionCount]Input{
	field.Down: {Down: true}, field.Up: {Up: true}, field.Left: {Left: true}, field.Right: {Right: true},
}

// route は、いまのマップの中で、arrived を満たすまでの最短の歩き方を返す。
func (p *player) route(arrived func(field.Walker) bool) []field.Direction {
	p.t.Helper()
	type step struct {
		walker field.Walker
		path   []field.Direction
	}
	queue, seen := []step{{walker: p.g.walker}}, map[field.Position]bool{p.g.walker.Position: true}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for d := field.Down; d < field.DirectionCount; d++ {
			next, moved := at.walker.Step(d)
			path := append(append([]field.Direction(nil), at.path...), d)
			if arrived(next) {
				return path
			}
			if _, exit := next.Exit(); moved && !exit && !seen[next.Position] {
				seen[next.Position] = true
				queue = append(queue, step{next, path})
			}
		}
	}
	p.t.Fatalf("no way from %+v", p.g.walker.Position)
	return nil
}

// walk は、arrived を満たすまで歩く。途中で出会った野生とは戦う。負けて別のマップに戻されたら false を返す。
func (p *player) walk(arrived func(field.Walker) bool) bool {
	p.t.Helper()
	from := p.g.walker.Map
	for !arrived(p.g.walker) {
		p.step(p.route(arrived)[0])
		if p.g.walker.Map != from {
			return arrived(p.g.walker)
		}
	}
	return true
}

func (p *player) step(d field.Direction) {
	p.t.Helper()
	p.press(directionInputs[d])
	for p.g.scene == walkScene && p.g.walkLeft > 0 {
		p.press(directionInputs[d])
	}
	p.press(release)
	if p.g.scene == battleScene {
		p.battle()
	}
}

// nextMap は、from から to へ行くときに、次に入るマップを返す。王者の間と星の塔は町とだけつながり、ほかは番号の順に並ぶ。
func nextMap(from, to field.MapID) field.MapID {
	switch {
	case from == field.Hall || from == field.Tower:
		return field.Town
	case (to == field.Hall || to == field.Tower) && from == field.Town:
		return to
	case to == field.Tower || to == field.Hall || to < from:
		return from - 1
	}
	return from + 1
}

// goTo は、隣のマップを順に通って to まで行く。途中で負けて町に戻ったら、町から行き直す。
func (p *player) goTo(to field.MapID) {
	p.t.Helper()
	for p.g.walker.Map != to {
		next := nextMap(p.g.walker.Map, to)
		p.walk(func(w field.Walker) bool {
			exit, ok := w.Exit()
			return w.Map == next || ok && exit == next
		})
	}
}

// examine は、spot の前まで歩いて A を押す。
func (p *player) examine(spot field.Spot) bool {
	p.t.Helper()
	if !p.walk(func(w field.Walker) bool { return w.Ahead() == spot }) {
		return false
	}
	p.tap(pressA)
	return true
}

func (p *player) rest() {
	p.t.Helper()
	p.goTo(field.Town)
	p.examine(field.RestHouse)
	p.tap(pressA)
	p.hear()
	if m := p.g.roster.Party[0]; m.HP != m.Stats.MaxHP {
		p.t.Fatal("resting did not heal")
	}
	if _, err := save.Decode(save.Encode(p.g.snapshot())); err != nil {
		p.t.Fatalf("this progress cannot be continued from a save: %v", err)
	}
}

func (p *player) hear() {
	p.t.Helper()
	for p.g.scene == sheetScene {
		p.tap(pressA)
	}
}

// train は、相棒が level になるまで、area を歩いて野生と戦う。HP が減ったら町で休む。
func (p *player) train(area field.MapID, level int) {
	p.t.Helper()
	for p.g.roster.Party[0].Level < level {
		if m := p.g.roster.Party[0]; m.HP*2 < m.Stats.MaxHP {
			p.rest()
		}
		p.goTo(area)
		wild := func(w field.Walker) bool {
			switch w.Map.Get().At(w.X, w.Y) {
			case field.TallGrass, field.Fern, field.CaveFloor, field.TowerFloor:
				return w.Map == area && w.Position != p.g.walker.Position
			}
			return false
		}
		p.step(p.route(wild)[0])
	}
}

// challenge は、休んでから area の spot にいる相手に挑む。負けたら、もう1レベル育てて挑み直す。
func (p *player) challenge(area field.MapID, spot field.Spot, id rivalID, training field.MapID) {
	p.t.Helper()
	for !p.g.defeated[id] {
		p.rest()
		p.goTo(area)
		if !p.examine(spot) {
			continue
		}
		p.hear()
		if p.g.scene != battleScene || p.g.fight.rival != id {
			p.t.Fatalf("%s did not start a battle", rivals[id].name)
		}
		p.battle()
		if p.g.scene == endingScene {
			return
		}
		if !p.g.defeated[id] {
			p.train(training, p.g.roster.Party[0].Level+1)
		}
	}
}

// battle は、いちばん効く攻撃を選び続けて、戦闘のあとの文章まで終える。
func (p *player) battle() {
	p.t.Helper()
	for p.g.scene == battleScene {
		f := p.g.fight
		switch {
		case len(f.pages) > 0:
			p.tap(pressA)
		case f.choice == chooseCommand:
			p.tap(pressA)
		case f.choice == chooseMove:
			p.selectItem(bestMove(f.battle))
		default: // 新しい技は覚えない。最初から選ばれている
			p.tap(pressA)
		}
	}
	p.hear()
}

func (p *player) selectItem(want int) {
	p.t.Helper()
	for p.g.fight.menus[p.g.fight.choice].Selected != want {
		p.tap(pressDown)
	}
	p.tap(pressA)
}

func bestMove(b battle.Battle) int {
	user, target := b.Parties[battle.Player].Current(), b.Parties[battle.Enemy].Current()
	factor := map[battle.Affinity]int{battle.Weak: 1, battle.Normal: 2, battle.Strong: 4}
	best, most := 0, -1
	for i, move := range user.Moves {
		if value := move.Power * factor[move.Element.Against(target.Species.Element)]; value > most {
			best, most = i, value
		}
	}
	return best
}

// 新しいゲームから、キー操作だけでエンディングを通り、タイトルに戻れることを確かめる。
// 操作を決めるときは状態を見るので、記録した操作の列だけでも同じ結末に着くことを、新しい Game で確かめ直す。
func TestInputsAloneLeadFromTheTitleToTheEnding(t *testing.T) {
	for i, starter := range battle.Starters {
		i := i
		t.Run(starter.Name, func(t *testing.T) {
			t.Parallel()
			p := &player{console: newConsole(), t: t}
			title := p.work.Pix
			p.tap(pressA)
			for n := 0; n < i; n++ {
				p.tap(pressDown)
			}
			p.tap(pressA)
			p.tap(pressA)
			p.hear()

			p.train(field.Grassland, 8)
			p.challenge(field.Grassland, field.GrasslandRival, nagi, field.Grassland)
			p.train(field.Forest, 12)
			p.challenge(field.Forest, field.ForestRival, shida, field.Forest)
			p.train(field.Cave, 18)
			p.challenge(field.Cave, field.CaveRival, ruri, field.Cave)
			p.challenge(field.Hall, field.HallChampion, champion, field.Cave)
			if p.g.scene != endingScene {
				t.Fatalf("scene %d after the champion, want the ending", p.g.scene)
			}
			for n := 0; n < len(endingStory)+2; n++ {
				p.tap(pressStart)
			}
			checkWalkingAt(t, p.g, field.Start().Position)
			p.challenge(field.Grassland, field.GrasslandRival, nagiRematch, field.Tower)
			p.challenge(field.Forest, field.ForestRival, shidaRematch, field.Tower)
			p.challenge(field.Cave, field.CaveRival, ruriRematch, field.Tower)
			p.challenge(field.Tower, field.TowerYomi, yomi, field.Tower)
			if p.g.scene != endingScene || !p.g.partTwo {
				t.Fatal("no second ending after Yomi")
			}
			t.Logf("reached the ending with %d inputs, partner Lv%d", len(p.inputs), p.g.roster.Party[0].Level)

			again := newConsole()
			for _, in := range p.inputs {
				again.press(in)
			}
			if again.g.scene != endingScene || again.work.Pix != p.work.Pix {
				t.Fatal("the same inputs did not lead to the same ending")
			}
			want := canvas.New()
			checkAndAdvance := func(page string) {
				t.Helper()
				if p.work.Pix != want.Pix {
					t.Fatalf("unexpected final ending screen: %s", page)
				}
				p.tap(pressA)
				again.press(pressA)
				again.press(release)
				if again.work.Pix != p.work.Pix {
					t.Fatalf("replay differs after %s", page)
				}
			}
			for _, story := range finalStory {
				p.g.drawCompanions(want)
				messageBox.Draw(want, &font.Font, messageBox.Pages(&font.Font, story)[0])
				checkAndAdvance(story)
			}
			want.Clear(colorSky)
			partner := p.g.roster.Party[0]
			statusBox.Draw(want, &font.Font, []string{
				"冒険の記録",
				"見つけた種類　" + p.g.discovered(),
				"試した合成　" + p.g.fusionCount(),
				p.g.purse(),
				"ヨミに勝った仲間",
				"　" + nameAndElement(partner.Species) + "Lv" + strconv.Itoa(partner.Level),
			})
			checkAndAdvance("冒険の記録")
			p.g.drawCompanions(want)
			font.Font.Draw(want, "おわり", (canvas.Width-font.Font.Width("おわり"))/2, 2, colorOutline)
			messageBox.Draw(want, &font.Font, []string{"AかSTARTで、タイトルに戻る"})
			checkAndAdvance("おわり")
			if again.work.Pix != title {
				t.Error("the ending did not return to the title")
			}
		})
	}
}
