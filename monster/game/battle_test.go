package game

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/common/text"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/field"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/roster"
)

var allSpecies = battle.AllSpecies()

var meadow = field.Position{Map: field.Grassland, X: 8, Y: 3}

// newBattle は、草原で wild に出会い、最初の文章を読み終えた状態を返す。
func newBattle(t *testing.T, wild battle.Monster, party ...battle.Monster) *Game {
	t.Helper()
	g := newWalk(t)
	g.walker.Position = meadow
	g.roster = roster.Roster{Party: party}
	startBattle(t, g, wild)
	return g
}

func startBattle(t *testing.T, g *Game, wild battle.Monster) {
	t.Helper()
	g.fight = newFight(battle.NewWildBattle(g.roster.Party, wild, g.bag, g.roster.HasRoom()))
	g.scene = battleScene
	read(t, g)
}

// read は、文章を最後まで送り、送った文章を返す。
func read(t *testing.T, g *Game) string {
	t.Helper()
	var all strings.Builder
	for n := 0; g.scene == battleScene && len(g.fight.pages) > 0; n++ {
		if n > 100 {
			t.Fatal("the messages never end")
		}
		left := len(g.fight.pages)
		all.WriteString(strings.Join(g.fight.pages[0].lines, "") + "\n")
		for i := 0; i < 2*barSteps; i++ {
			play(t, g, release)
		}
		play(t, g, pressA)
		if g.scene == battleScene && len(g.fight.pages) != left-1 {
			t.Fatal("A did not turn the page")
		}
	}
	play(t, g, release)
	return all.String()
}

// choose は、いまのメニューで want 番の項目を、キー操作で選んで決める。
func choose(t *testing.T, g *Game, want int) {
	t.Helper()
	menu := func() text.Menu { return g.fight.menus[g.fight.choice] }
	if columns := max(menu().Columns, 1); menu().Selected%columns != want%columns {
		play(t, g, Input{Right: true}, release)
	}
	for n := 0; menu().Selected != want; n++ {
		if n > len(menu().Items) {
			t.Fatalf("could not reach item %d", want)
		}
		play(t, g, pressDown, release)
	}
	play(t, g, pressA, release)
}

func with(m battle.Monster, hp int) battle.Monster {
	m.HP = hp
	return m
}

func assertBackAt(t *testing.T, g *Game, want field.Position) {
	t.Helper()
	if g.scene != walkScene || g.walker.Position != want {
		t.Fatalf("scene %d at %+v, want walking at %+v", g.scene, g.walker.Position, want)
	}
	hold(t, g, Input{Right: true})
	want.X++
	if g.walker.Position != want {
		t.Fatalf("could not walk on: at %+v, want %+v", g.walker.Position, want)
	}
}

func TestWinningReturnsToTheSamePlace(t *testing.T) {
	g := newBattle(t, with(battle.NewMonster(&battle.Tsuchikoron, 2), 1), battle.NewMonster(&battle.Hidaneko, 5))
	choose(t, g, commandFight)
	choose(t, g, 0)
	if got := read(t, g); !strings.Contains(got, "野生のツチコロンに勝った") {
		t.Errorf("messages = %q", got)
	}
	assertBackAt(t, g, meadow)
}

func TestFleeingReturnsToTheSamePlace(t *testing.T) {
	g := newBattle(t, battle.NewMonster(&battle.Watapoko, 2), battle.NewMonster(&battle.Hidaneko, 5))
	choose(t, g, commandFlee)
	read(t, g)
	assertBackAt(t, g, meadow)
}

func TestCaughtMonsterFightsInTheNextBattle(t *testing.T) {
	g := newBattle(t, with(battle.NewMonster(&battle.Watapoko, 3), 1), battle.NewMonster(&battle.Tsutamaru, 5))
	for throws := 0; g.scene == battleScene; throws++ {
		if throws == startingBag[battle.CatchBell] {
			t.Fatal("never caught a weakened monster")
		}
		choose(t, g, commandCatch)
		read(t, g)
	}
	if len(g.roster.Party) != 2 || g.roster.Party[1].Species != &battle.Watapoko {
		t.Fatalf("party = %+v, want the caught monster in it", g.roster.Party)
	}
	if g.bag[battle.CatchBell] >= startingBag[battle.CatchBell] {
		t.Error("the bells were not used up")
	}
	assertBackAt(t, g, meadow)

	g.roster.Party[1].HP = g.roster.Party[1].Stats.MaxHP
	startBattle(t, g, battle.NewMonster(&battle.Tsuchikoron, 2))
	choose(t, g, commandSwitch)
	choose(t, g, 1)
	if got := read(t, g); !strings.Contains(got, "ワタポコが前に出た") {
		t.Errorf("messages = %q", got)
	}
	if got := g.fight.battle.Parties[battle.Player].Current().Species; got != &battle.Watapoko {
		t.Errorf("%s is fighting, want the caught monster", got.Name)
	}
}

func TestMonsterCaughtWithAFullPartyGoesToStorage(t *testing.T) {
	party := make([]battle.Monster, roster.MaxParty)
	for i := range party {
		party[i] = battle.NewMonster(&battle.Shizukurage, 5)
	}
	g := newBattle(t, with(battle.NewMonster(&battle.Watapoko, 3), 1), party...)
	var last string
	for g.scene == battleScene {
		choose(t, g, commandCatch)
		last = read(t, g)
	}
	if len(g.roster.Party) != roster.MaxParty || len(g.roster.Storage) != 1 || !strings.Contains(last, "預かり所") {
		t.Errorf("party %d, storage %d, messages %q", len(g.roster.Party), len(g.roster.Storage), last)
	}
}

func TestLosingEveryoneRestsInTownAndTheGameGoesOn(t *testing.T) {
	g := newBattle(t, battle.NewMonster(&battle.Soyosuzume, 50),
		battle.NewMonster(&battle.Hidaneko, 5), battle.NewMonster(&battle.Shizukurage, 5))
	// 相手が攻撃しない技を選ぶこともあるので、倒れるまで続ける。
	fightOn := func() (messages string) {
		for g.scene == battleScene && g.fight.choice == chooseCommand {
			choose(t, g, commandFight)
			choose(t, g, 2)
			messages = read(t, g)
		}
		return messages
	}
	fightOn()

	if g.fight.choice != chooseReplacement {
		t.Fatal("no replacement was asked for")
	}
	play(t, g, pressB, release)
	if g.fight.choice != chooseReplacement {
		t.Fatal("the replacement was skipped with B")
	}
	choose(t, g, 0)
	if got := read(t, g); !strings.Contains(got, "倒れていて戦えない") {
		t.Errorf("choosing the fainted one said %q", got)
	}
	choose(t, g, 1)
	read(t, g)
	if got := fightOn(); !strings.Contains(got, "町に戻って") {
		t.Errorf("messages = %q", got)
	}

	for _, m := range g.roster.Party {
		if m.HP != m.Stats.MaxHP {
			t.Errorf("%s has %d/%d HP", m.Species.Name, m.HP, m.Stats.MaxHP)
		}
	}
	if g.walker.Map != field.Town {
		t.Fatalf("on map %d, want the town", g.walker.Map)
	}
	for i := 0; i < 20 && g.walker.Map == field.Town; i++ {
		hold(t, g, Input{Right: true})
	}
	if g.walker.Map != field.Grassland {
		t.Error("could not walk back to the grassland")
	}
	startBattle(t, g, battle.NewMonster(&battle.Watapoko, 2))
	if got := g.fight.shown()[battle.Player].Current(); got.Fainted() || got.Ailment != battle.Healthy {
		t.Errorf("the next battle starts with %+v", got)
	}
}

func TestBGoesBackOneChoiceWithoutUsingATurn(t *testing.T) {
	g := newBattle(t, battle.NewMonster(&battle.Watapoko, 3), with(battle.NewMonster(&battle.Hidaneko, 5), 10))
	before := g.fight.battle
	command := render(g)
	play(t, g, pressB, release)
	if render(g) != command {
		t.Error("B on the first menu changed the screen")
	}
	for _, c := range []int{commandFight, commandItem, commandSwitch} {
		choose(t, g, c)
		opened := render(g)
		if c == commandItem {
			choose(t, g, 0)
			play(t, g, pressB, release)
			if render(g) != opened {
				t.Error("B on the target did not return to the items")
			}
		}
		play(t, g, pressB, release)
		if g.fight.choice != chooseCommand || g.fight.menus[chooseCommand].Selected != c {
			t.Errorf("command %d: B did not return to the same command", c)
		}
	}
	if !reflect.DeepEqual(g.fight.battle, before) {
		t.Error("the battle went on")
	}
}

func TestChoicesThatCannotBeMadeSayWhyWithoutUsingATurn(t *testing.T) {
	full := battle.NewMonster(&battle.Hidaneko, 5)
	for name, tt := range map[string]struct {
		bag   battle.Bag
		picks []int
		want  string
	}{
		"no bell":            {battle.Bag{}, []int{commandCatch}, "もう持っていない"},
		"no item":            {battle.Bag{}, []int{commandItem, 0}, "もう持っていない"},
		"item at full HP":    {startingBag, []int{commandItem, 0, 0}, "効果がない"},
		"already in battle":  {startingBag, []int{commandSwitch, 0}, "もう前に出ている"},
		"fainted in reserve": {startingBag, []int{commandSwitch, 1}, "倒れていて戦えない"},
	} {
		g := newWalk(t)
		g.bag = tt.bag
		g.roster = roster.Roster{Party: []battle.Monster{full, with(full, 0)}}
		startBattle(t, g, battle.NewMonster(&battle.Watapoko, 3))
		before := g.fight.battle
		for _, pick := range tt.picks {
			choose(t, g, pick)
		}
		choice := g.fight.choice
		if got := read(t, g); !strings.Contains(got, tt.want) {
			t.Errorf("%s: messages = %q, want %q", name, got, tt.want)
		}
		if !reflect.DeepEqual(g.fight.battle, before) || g.fight.choice != choice {
			t.Errorf("%s: the battle went on or the menu closed", name)
		}
	}
}

func TestHealingItemChangesTheShownHP(t *testing.T) {
	g := newBattle(t, battle.NewMonster(&battle.Watapoko, 2),
		battle.NewMonster(&battle.Hidaneko, 5), with(battle.NewMonster(&battle.Tsutamaru, 5), 10))
	choose(t, g, commandItem)
	choose(t, g, 0)
	choose(t, g, 1)
	if got := read(t, g); !strings.Contains(got, "ツタマルにいやしのみを使った") {
		t.Errorf("messages = %q", got)
	}
	choose(t, g, commandSwitch)
	if got := g.fight.menus[chooseSwitch].Items[1]; !strings.Contains(got, " 50/ 98") {
		t.Errorf("list shows %q, want the healed HP", got)
	}
}

func TestMoveMenuShowsNameAndElement(t *testing.T) {
	g := newBattle(t, battle.NewMonster(&battle.Watapoko, 2), battle.NewMonster(&battle.Hidaneko, 5))
	choose(t, g, commandFight)
	for i, m := range battle.Hidaneko.Moves {
		if item := g.fight.menus[chooseMove].Items[i]; !strings.Contains(item, m.Name) || !strings.Contains(item, m.Element.Name()) {
			t.Errorf("item %d = %q, want %s and %s", i, item, m.Name, m.Element.Name())
		}
	}
}

func TestAffinityIsTold(t *testing.T) {
	for _, tt := range []struct {
		target       *battle.Species
		strong, weak bool
	}{
		{target: &battle.Watapoko, strong: true}, {target: &battle.Shizukurage, weak: true}, {target: &battle.Soyosuzume},
	} {
		g := newBattle(t, battle.NewMonster(tt.target, 50), battle.NewMonster(&battle.Hidaneko, 99))
		choose(t, g, commandFight)
		choose(t, g, 0)
		// 相手の技にも相性の文章が付くので、自分の技のページだけを見る。
		var got string
		for _, p := range g.fight.pages {
			if message := strings.Join(p.lines, ""); strings.HasPrefix(message, "ヒダネコのしっぽび！") {
				got = message
			}
		}
		if got == "" {
			t.Fatalf("against %s: the move was not told", tt.target.Name)
		}
		if strings.Contains(got, "有利な技") != tt.strong || strings.Contains(got, "不利な技") != tt.weak {
			t.Errorf("against %s: message = %q, want strong %t, weak %t", tt.target.Name, got, tt.strong, tt.weak)
		}
	}
}

// 名前と数値が最大の長さでも、文章は1ページに、メニューは枠の中に収まる。
func TestLongestTextsFit(t *testing.T) {
	big := func(s *battle.Species) battle.Combatant {
		m := battle.NewMonster(s, 100)
		m.Stats.MaxHP, m.HP = 999, 999
		return battle.Combatant{Monster: m}
	}
	fits := func(box text.Box, items []string, columns int) {
		t.Helper()
		limit := (box.Width-12)/columns - 10
		for _, item := range items {
			if width := font.Font.Width(item); width > limit {
				t.Errorf("%q is %d wide, want at most %d", item, width, limit)
			}
		}
		if rows := (len(items) + columns - 1) / columns; rows*text.LineHeight > box.Height-6 {
			t.Errorf("%d rows do not fit in %d", rows, box.Height)
		}
	}
	for _, s := range allSpecies {
		c := big(s)
		parties := [2]battle.Party{{Members: []battle.Combatant{c}}, {Members: []battle.Combatant{c}}}
		onePage := func(events ...battle.Event) {
			t.Helper()
			for id := noRival; id < rivalCount; id++ {
				if pages := narrate(parties, events, id); len(pages) != 1 {
					t.Errorf("%s: %d pages: %+v", s.Name, len(pages), pages)
				}
			}
		}
		for _, side := range []battle.Side{battle.Player, battle.Enemy} {
			for _, m := range append(s.MovesLearned(0, battle.MaxLevel), s.Moves...) {
				used := battle.Event{Kind: battle.MoveUsed, Side: side, Move: m}
				hit := battle.Event{Kind: battle.Damaged, Side: side.Opponent(), Affinity: battle.Weak}
				onePage(used, hit, battle.Event{Kind: battle.Fainted, Side: side.Opponent()})
				onePage(used, battle.Event{Kind: battle.StageChanged, Side: side.Opponent(), Stat: battle.SpeedStat, StageChange: -1})
				onePage(used, battle.Event{Kind: battle.AilmentStarted, Side: side.Opponent(), Ailment: battle.Poisoned})
				onePage(used, battle.Event{Kind: battle.NoEffect, Side: side.Opponent()})
			}
			hurt := battle.Event{Kind: battle.AilmentHurt, Side: side, Ailment: battle.Poisoned}
			onePage(hurt, battle.Event{Kind: battle.Fainted, Side: side})
			onePage(hurt, battle.Event{Kind: battle.AilmentEnded, Side: side, Ailment: battle.Poisoned})
			onePage(battle.Event{Kind: battle.Immobilized, Side: side, Ailment: battle.Numbed})
		}
		onePage(battle.Event{Kind: battle.ItemUsed, Item: battle.CureHerb}, battle.Event{Kind: battle.Cured, Ailment: battle.Numbed})

		f := &fight{battle: battle.Battle{Parties: parties, Bag: battle.Bag{99, 99, 99}}}
		fits(messageBox, f.newMenu(chooseMove).Items, 1)
		for _, m := range s.MovesLearned(0, battle.MaxLevel) {
			four, _ := c.Learn(m)
			f := newFight(battle.NewBattle([]battle.Monster{four}, []battle.Monster{four}))
			f.lessons = []lesson{{move: m}}
			moves := f.newMenu(chooseMove).Items
			fits(moveBox(len(moves)), moves, 1)
			fits(partyBox, f.newMenu(chooseForget).Items, 1)
			fits(messageBox, f.forgetPrompt(), 1)
		}
		fits(commandBox, f.newMenu(chooseItem).Items, 1)
		fits(commandBox, f.newMenu(chooseCommand).Items, 2)
		c.HP = 0
		fits(partyBox, []string{memberLine(c, false), "", "", ""}, 1)
		if width := font.Font.Width(s.Name + "Lv100"); width > gaugeWidth {
			t.Errorf("%s: the panel needs %d", s.Name, width)
		}
		if width := font.Font.Width("HP 999/999しびれ"); width > gaugeWidth {
			t.Errorf("the panel needs %d", width)
		}
		if width := font.Font.Width(s.Name + "は"); width > promptBox.Width-12 {
			t.Errorf("%s: the prompt needs %d", s.Name, width)
		}
	}
}

func TestEveryMonsterHasItsOwnPicture(t *testing.T) {
	g := New(&memory{})
	seen := map[string]string{}
	for _, s := range allSpecies {
		for _, side := range []battle.Side{battle.Player, battle.Enemy} {
			img := g.pictureOf(s, side)
			if img.Width > pictureSize || img.Height > pictureSize {
				t.Errorf("%s: the picture is %dx%d, want at most %dx%d", s.Name, img.Width, img.Height, pictureSize, pictureSize)
			}
			if other, ok := seen[string(img.Pix)]; ok {
				t.Errorf("%s looks the same as %s", s.Name, other)
			}
			seen[string(img.Pix)] = s.Name
		}
	}
}

// でたらめに操作しても、画面の HP と異常は戦闘の結果と一致し、戦闘は必ず終わって歩ける。
func TestRandomPlayKeepsTheScreenInStepWithTheBattle(t *testing.T) {
	rng := math.NewSource(1)
	g := newWalk(t)
	inputs := []Input{pressA, pressA, pressA, pressB, pressDown, {Up: true}, {Right: true}, {Left: true}}
	c := canvas.New()
	battles, defeats := 0, 0
	for i := 0; i < 3000; i++ {
		if g.scene == walkScene {
			battles++
			level := 2 + rng.Intn(8)
			g.fight = newFight(battle.NewWildBattle(g.roster.Party, battle.NewMonster(allSpecies[rng.Intn(6)], level), startingBag, true))
			g.scene = battleScene
			g.walker.Position = meadow
		}
		g.Update(inputs[rng.Intn(len(inputs))])
		g.Update(release)
		g.Draw(c)
		f := g.fight
		if last := len(f.pages) - 1; last >= 0 {
			for side, p := range f.pages[last].parties {
				want := f.battle.Parties[side]
				if p.Active != want.Active {
					t.Fatalf("step %d: %d is shown, want %d", i, p.Active, want.Active)
				}
				for n, m := range p.Members {
					if m.HP != want.Members[n].HP || m.Ailment != want.Members[n].Ailment {
						t.Fatalf("step %d: shown %+v, want %+v", i, m, want.Members[n])
					}
				}
			}
		} else if f.bars != [2]int{f.battle.Parties[0].Current().HP, f.battle.Parties[1].Current().HP} {
			t.Fatalf("step %d: bars %v do not match the battle", i, f.bars)
		}
		if g.scene == walkScene && g.walker.Map == field.Town {
			defeats++
		}
	}
	if battles < 20 || defeats == 0 {
		t.Errorf("only %d battles and %d defeats were played", battles, defeats)
	}
}
