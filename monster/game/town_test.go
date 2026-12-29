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

var pressStart = Input{Confirm: true, Menu: true}

// visit は、町の (x, y) に上を向いて立ち、A で調べた状態を返す。
func visit(t *testing.T, x, y int, r roster.Roster) *Game {
	t.Helper()
	g := newWalk(t)
	g.roster = r
	g.walker.Position = field.Position{Map: field.Town, X: x, Y: y}
	play(t, g, release, Input{Up: true}, release, pressA, release)
	if g.scene != sheetScene {
		t.Fatalf("nothing happened at (%d, %d)", x, y)
	}
	return g
}

func visitRest(t *testing.T, r roster.Roster) *Game    { return visit(t, 9, 5, r) }
func visitShop(t *testing.T, r roster.Roster) *Game    { return visit(t, 4, 5, r) }
func visitStorage(t *testing.T, r roster.Roster) *Game { return visit(t, 15, 5, r) }

// pick は、開いているメニューの want 番を、キー操作で選んで決める。
func pick(t *testing.T, g *Game, want int) {
	t.Helper()
	menu := func() text.Menu { return g.sheets[len(g.sheets)-1].menu }
	for n := 0; menu().Selected != want; n++ {
		if n > len(menu().Items) {
			t.Fatalf("could not reach item %d", want)
		}
		play(t, g, pressDown, release)
	}
	play(t, g, pressA, release)
}

// hear は、文章を最後まで送り、送った文章を返す。
func hear(t *testing.T, g *Game) string {
	t.Helper()
	var all strings.Builder
	for len(g.notices) > 0 {
		all.WriteString(strings.Join(g.notices[0], ""))
		play(t, g, pressA, release)
	}
	return all.String()
}

func party(size int) []battle.Monster {
	members := make([]battle.Monster, size)
	for i := range members {
		members[i] = battle.NewMonster(allSpecies[i], 5+i)
	}
	return members
}

func TestRestHealsEveryoneForFree(t *testing.T) {
	want := roster.Roster{Party: party(4)}
	hurt := roster.Roster{Party: party(4)}
	hurt.Party[0].HP, hurt.Party[1].HP, hurt.Party[2].HP = 0, 1, 0
	g := visitRest(t, hurt)
	g.money = 0
	pick(t, g, no)
	if g.scene != walkScene || !reflect.DeepEqual(g.roster, hurt) {
		t.Fatal("declining did not leave everything as it was")
	}
	play(t, g, pressA, release)
	pick(t, g, yes)
	assertContains(t, hear(t, g), "元気になった")
	if !reflect.DeepEqual(g.roster, want) || g.money != 0 || g.scene != walkScene {
		t.Errorf("roster %+v, money %d, scene %d", g.roster, g.money, g.scene)
	}
}

func TestBuyingTakesThePriceAndAddsTheItem(t *testing.T) {
	for i, item := range battle.Items {
		for q, n := range quantities {
			g := visitShop(t, roster.Roster{Party: party(1)})
			g.money = 1000
			before := g.bag
			pick(t, g, i)
			pick(t, g, q)
			assertContains(t, hear(t, g), item.Name(), "買った")
			want := before
			want[item] += n
			if g.bag != want || g.money != 1000-n*item.Price() {
				t.Errorf("%d of %s: bag %v, money %d", n, item.Name(), g.bag, g.money)
			}
		}
	}
}

func TestExactMoneyIsEnough(t *testing.T) {
	g := visitShop(t, roster.Roster{Party: party(1)})
	g.money = battle.CatchBell.Price()
	pick(t, g, 0)
	pick(t, g, 0)
	if g.money != 0 || g.bag[battle.CatchBell] != startingBag[battle.CatchBell]+1 {
		t.Errorf("bag %v, money %d", g.bag, g.money)
	}
}

func TestRefusedPurchaseChangesNothing(t *testing.T) {
	for name, tt := range map[string]struct {
		money, held int
		want        string
	}{
		"one coin short":  {battle.CatchBell.Price() - 1, 0, "お金が足りない"},
		"cannot hold one": {battle.MaxMoney, battle.MaxItems, "持てない"},
	} {
		g := visitShop(t, roster.Roster{Party: party(1)})
		g.money = tt.money
		g.bag[battle.CatchBell] = tt.held
		before := g.bag
		pick(t, g, 0)
		pick(t, g, 0)
		assertContains(t, hear(t, g), tt.want)
		if g.bag != before || g.money != tt.money {
			t.Errorf("%s: bag %v, money %d", name, g.bag, g.money)
		}
	}
}

const (
	deposit = iota
	withdraw
	swap
)

func TestStorageMovesTheChosenMonsters(t *testing.T) {
	all := party(6)
	r := roster.Roster{Party: all[:2:2], Storage: all[2:4:4]}
	for name, tt := range map[string]struct {
		picks          []int
		party, storage []battle.Monster
	}{
		"deposit":  {[]int{deposit, 1}, all[:1], []battle.Monster{all[2], all[3], all[1]}},
		"withdraw": {[]int{withdraw, 1}, []battle.Monster{all[0], all[1], all[3]}, all[2:3]},
		"swap":     {[]int{swap, 1, 0}, []battle.Monster{all[0], all[2]}, []battle.Monster{all[1], all[3]}},
	} {
		g := visitStorage(t, r)
		for _, p := range tt.picks {
			pick(t, g, p)
		}
		hear(t, g)
		if want := (roster.Roster{Party: tt.party, Storage: tt.storage}); !reflect.DeepEqual(g.roster, want) {
			t.Errorf("%s: roster = %+v, want %+v", name, g.roster, want)
		}
	}
}

func TestFullPartyCannotWithdrawButCanSwap(t *testing.T) {
	r := roster.Roster{Party: party(4), Storage: party(6)[5:]}
	g := visitStorage(t, r)
	pick(t, g, withdraw)
	pick(t, g, 0)
	assertContains(t, hear(t, g), "引き取れない")
	if !reflect.DeepEqual(g.roster, r) {
		t.Fatal("the refused withdrawal changed the roster")
	}
	play(t, g, pressB, release)
	pick(t, g, swap)
	pick(t, g, 3)
	pick(t, g, 0)
	hear(t, g)
	if len(g.roster.Party) != 4 || g.roster.Party[3].Species != r.Storage[0].Species || g.roster.Storage[0].Species != r.Party[3].Species {
		t.Errorf("roster = %+v", g.roster)
	}
}

func TestStorageRefusalsSayWhy(t *testing.T) {
	oneStanding := party(2)
	oneStanding[1].HP = 0
	full := make([]battle.Monster, roster.MaxStorage)
	for i := range full {
		full[i] = party(1)[0]
	}
	for name, tt := range map[string]struct {
		r     roster.Roster
		picks []int
		want  string
	}{
		"last one":            {roster.Roster{Party: party(1)}, []int{deposit, 0}, "最後の1匹"},
		"last standing one":   {roster.Roster{Party: oneStanding}, []int{deposit, 0}, "戦えるモンスター"},
		"swap for a fainted":  {roster.Roster{Party: party(1), Storage: oneStanding[1:]}, []int{swap, 0, 0}, "戦えるモンスター"},
		"full storage":        {roster.Roster{Party: party(2), Storage: full}, []int{deposit, 0}, "いっぱい"},
		"nobody to withdraw":  {roster.Roster{Party: party(2)}, []int{withdraw}, "預けているモンスターはいない"},
		"nobody to swap with": {roster.Roster{Party: party(2)}, []int{swap}, "預けているモンスターはいない"},
	} {
		g := visitStorage(t, tt.r)
		for _, p := range tt.picks {
			pick(t, g, p)
		}
		if got := hear(t, g); !strings.Contains(got, tt.want) {
			t.Errorf("%s: said %q, want %q", name, got, tt.want)
		}
		if !reflect.DeepEqual(g.roster, tt.r) {
			t.Errorf("%s: the roster changed", name)
		}
	}
}

func TestWithdrawingTheLastStoredOneClosesTheList(t *testing.T) {
	g := visitStorage(t, roster.Roster{Party: party(1), Storage: party(2)[1:]})
	pick(t, g, withdraw)
	pick(t, g, 0)
	hear(t, g)
	pick(t, g, withdraw)
	assertContains(t, hear(t, g), "預けているモンスターはいない")
	play(t, g, pressB, release)
	if g.scene != walkScene {
		t.Error("B did not leave the storage")
	}
}

func TestStartOpensTheMenuAndBReturnsToTheSamePlace(t *testing.T) {
	g := newWalk(t)
	g.walker.Position = meadow
	play(t, g, release)
	before, position := render(g), g.walker
	play(t, g, pressStart, release)
	if render(g) == before {
		t.Fatal("START did not open the menu")
	}
	play(t, g, pressDown, release, pressB, release)
	if render(g) != before || g.walker != position {
		t.Fatal("B did not return to the same place")
	}
	assertBackAt(t, g, meadow)
}

func TestStartPressedInTheMiddleOfAStepOpensTheMenuOnArrival(t *testing.T) {
	g := newWalk(t)
	want := g.walker.Position
	want.X++
	right := Input{Right: true}
	play(t, g, right, Input{Right: true, Confirm: true, Menu: true}, right, right, right)
	if g.scene != sheetScene || g.walker.Position != want {
		t.Errorf("scene %d at %+v, want the menu at %+v", g.scene, g.walker.Position, want)
	}
}

func TestPartyScreenShowsAbilitiesAndMovesAndReorders(t *testing.T) {
	g := newWalk(t)
	g.roster.Party = party(3)
	play(t, g, pressStart, release)
	pick(t, g, 0)
	play(t, g, pressDown, release)
	list := render(g)
	pick(t, g, 1)
	pick(t, g, 0)
	want := canvas.New()
	g.drawField(want)
	g.drawStatus(want, g.roster.Party[1])
	if render(g) != want.Pix {
		t.Error("the chosen monster is not shown")
	}
	play(t, g, pressB, release, pressB, release)
	if render(g) != list {
		t.Error("B did not return to the list")
	}

	pick(t, g, 1)
	pick(t, g, 1)
	pick(t, g, 2)
	all := party(3)
	if want := []battle.Monster{all[0], all[2], all[1]}; !reflect.DeepEqual(g.roster.Party, want) {
		t.Errorf("party = %+v, want %+v", g.roster.Party, want)
	}
}

func TestStatusTellsEveryAbility(t *testing.T) {
	m := battle.NewMonster(&battle.Hidaneko, 5).GainExp(12)
	m.HP = 7
	assertContains(t, strings.Join(statusLines(m), "\n"),
		"ヒダネコ（ひ）Lv5", "HP 7/84", "攻撃24", "防御19", "素早さ23", "あと48")
}

func TestBerryFromTheMenuHealsAndOtherItemsAreForBattle(t *testing.T) {
	g := newWalk(t)
	g.roster.Party = party(2)
	g.roster.Party[1].HP = 1
	g.bag = battle.Bag{1, 1, 1}
	play(t, g, pressStart, release)
	pick(t, g, 1)
	for _, i := range []int{0, 2} {
		pick(t, g, i)
		assertContains(t, hear(t, g), "戦いの中で使う")
	}
	pick(t, g, 1)
	pick(t, g, 0)
	assertContains(t, hear(t, g), "効果がない")
	if g.bag != (battle.Bag{1, 1, 1}) {
		t.Fatalf("bag = %v after refusals", g.bag)
	}
	pick(t, g, 1)
	assertContains(t, hear(t, g), "回復した")
	if g.roster.Party[1].HP != 1+battle.HealAmount || g.bag != (battle.Bag{1, 0, 1}) {
		t.Errorf("HP %d, bag %v", g.roster.Party[1].HP, g.bag)
	}
	pick(t, g, 1)
	assertContains(t, hear(t, g), "もう持っていない")
}

func TestOnlyWinningGivesMoney(t *testing.T) {
	g := newBattle(t, weakWild(3), battle.NewMonster(&battle.Hidaneko, 5))
	g.money = 0
	assertContains(t, win(t, g), "30コインを手に入れた")
	if g.money != 30 {
		t.Errorf("money = %d, want 30", g.money)
	}

	g = newBattle(t, weakWild(3), battle.NewMonster(&battle.Hidaneko, 5))
	g.money = battle.MaxMoney - 5
	assertContains(t, win(t, g), "5コインを手に入れた")
	if g.money != battle.MaxMoney {
		t.Errorf("money = %d, want the maximum", g.money)
	}

	g = newBattle(t, weakWild(3), battle.NewMonster(&battle.Hidaneko, 5))
	choose(t, g, commandFlee)
	read(t, g)
	if g.money != startingMoney {
		t.Errorf("fleeing changed the money to %d", g.money)
	}
}

// お金も道具もなく、戦える1匹も瀕死に近い状態から、町で回復し、歩いて草原に出て、勝ってお金を得る。
func TestGameGoesOnWithoutMoneyOrItems(t *testing.T) {
	r := roster.Roster{Party: party(2)}
	r.Party[0].HP, r.Party[1].HP = 1, 0
	g := visitRest(t, r)
	g.money, g.bag = 0, battle.Bag{}
	pick(t, g, yes)
	hear(t, g)

	hold(t, g, Input{Down: true})
	for i := 0; i < 20 && g.walker.Map == field.Town; i++ {
		hold(t, g, Input{Right: true})
	}
	if g.walker.Map != field.Grassland {
		t.Fatal("could not reach the grassland")
	}
	for fights := 0; g.money == 0; fights++ {
		if fights == 20 {
			t.Fatal("never earned money")
		}
		startBattle(t, g, battle.NewMonster(&battle.Watapoko, 3))
		for n := 0; g.scene == battleScene; n++ {
			if n > 100 {
				t.Fatal("the battle never ends")
			}
			if g.fight.choice == chooseReplacement {
				choose(t, g, 1)
				read(t, g)
				continue
			}
			win(t, g)
		}
	}
}

func TestTownspeopleExplain(t *testing.T) {
	r := roster.Roster{Party: party(1)}
	for _, guide := range [][]string{townGuide[:], gateGuide[:], towerGuide[:]} {
		for _, message := range guide {
			if pages := messageBox.Pages(&font.Font, message); len(pages) != 1 {
				t.Errorf("%q takes %d pages", message, len(pages))
			}
		}
	}
	assertContains(t, hear(t, visit(t, 7, 6, r)), "休み所", "道具屋", "預かり所", "START")
	assertContains(t, hear(t, visit(t, 17, 6, r)), "草原")
}

// assertSheetFits は、s のどの項目も枠の幅に、どの問いかけも1ページに収まることを確かめる。
func assertSheetFits(t *testing.T, name string, s sheet) {
	t.Helper()
	const margins = 2*6 + 10 // 左右の余白と、選んでいる印の幅。common/text の Menu.Draw と同じ値
	for i, item := range s.menu.Items {
		if width := font.Font.Width(item); width > s.box.Width-margins {
			t.Errorf("%s: %q is %d wide", name, item, width)
		}
		if pages := messageBox.Pages(&font.Font, s.prompt(i)); len(pages) != 1 {
			t.Errorf("%s: the prompt has %d pages: %q", name, len(pages), pages)
		}
	}
}

// 開くメニューのすべてを、名前と数値が最大の長さでたどり、枠に収まることを確かめる。
func TestLongestSheetsFit(t *testing.T) {
	big := battle.NewMonster(&battle.Shizukurage, battle.MaxLevel)
	big.Stats = battle.Stats{MaxHP: 999, Attack: 999, Defense: 999, Speed: 999}
	four := []battle.Monster{big, big, big, big}
	g := newWalk(t)
	g.roster = roster.Roster{Party: four, Storage: append(four[:4:4], four...)}
	g.money, g.bag = battle.MaxMoney, battle.Bag{99, 99, 99}
	for name, open := range map[string]func(){
		"start": g.openStartMenu, "save": g.openSave, "overwrite": func() { g.saveErr = nil; g.openSave() },
		"party": g.openParty, "bag": g.openBag, "rest": g.openRest, "shop": g.openShop,
		"storage": g.openStorage, "deposit": g.openDeposit, "withdraw": g.openWithdraw, "swap": g.openSwap,
		"member": func() { g.openMember(0) }, "reorder": func() { g.openReorder(0) },
		"berry":    func() { g.useItem(battle.HealBerry) },
		"quantity": func() { g.openQuantity(battle.CatchBell) },
		"stored":   func() { g.openSwap(); g.sheets[len(g.sheets)-1].pick(0) },
	} {
		g.sheets = nil
		open()
		s := g.sheets[len(g.sheets)-1]
		assertSheetFits(t, name, s)
		if rows := min(len(s.menu.Items), listRows); rows*text.LineHeight > s.box.Height-6 {
			t.Errorf("%s: %d rows do not fit", name, rows)
		}
	}
	for _, s := range allSpecies {
		big.Species = s
		low := big
		low.Level = battle.MaxLevel - 1
		for _, line := range append(statusLines(big), statusLines(low)...) {
			if width := font.Font.Width(line); width > besideWidth {
				t.Errorf("status %q is %d wide", line, width)
			}
		}
	}
}

// でたらめに操作しても、モンスターは増減せず、戦える1匹が手持ちに残り、お金と道具は範囲に収まる。
func TestRandomTownPlayNeverBreaksTheRules(t *testing.T) {
	rng := math.NewSource(1)
	inputs := []Input{pressA, pressA, pressA, pressB, pressDown, {Up: true}, {Left: true}, {Right: true}}
	spots := []field.Position{{X: 4, Y: 5}, {X: 9, Y: 5}, {X: 15, Y: 5}, {X: 7, Y: 6}, {X: 1, Y: 1}}
	g := newWalk(t)
	all := party(6)
	all[1].HP, all[4].HP, all[5].HP = 0, 0, 3
	g.roster = roster.Roster{Party: all[:3:3], Storage: all[3:]}
	g.money = 5000
	visits := 0
	for i := 0; i < 20000; i++ {
		if g.scene == walkScene && g.walkLeft == 0 {
			visits++
			g.walker = field.Walker{Position: spots[rng.Intn(len(spots))], Facing: field.Up}
			if g.walker.X == 1 {
				g.Update(pressStart)
			} else {
				g.Update(pressA)
			}
		}
		g.Update(inputs[rng.Intn(len(inputs))])
		g.Update(release)
		standing := false
		for _, m := range g.roster.Party {
			standing = standing || !m.Fainted()
		}
		if size := len(g.roster.Party); !standing || size > roster.MaxParty || size+len(g.roster.Storage) != 6 {
			t.Fatalf("step %d: roster = %+v", i, g.roster)
		}
		if g.money < 0 {
			t.Fatalf("step %d: money = %d", i, g.money)
		}
		for _, n := range g.bag {
			if n < 0 || n > battle.MaxItems {
				t.Fatalf("step %d: bag = %v", i, g.bag)
			}
		}
	}
	if visits < 100 {
		t.Errorf("only %d visits", visits)
	}
}

func TestTownDoorAndSignOpenSameFacility(t *testing.T) {
	for x, name := range map[int]string{4: "道具屋", 9: "休み所", 14: "預かり所"} {
		for _, front := range []int{x, x + 1} {
			g := visit(t, front, 5, roster.Roster{})
			if g.walker.Y != 5 || !strings.Contains(g.sheets[0].prompt(0), name) {
				t.Errorf("expected %s from (%d, 5)", name, front)
			}
		}
	}
}

func TestTownRoofsDistinguishFacilities(t *testing.T) {
	g := New(noBackup{})
	town := &g.art.maps[field.Town]
	seen := map[canvas.Tile]bool{}
	for _, x := range []int{4, 9, 14} {
		roof := *town.at(x, 3)
		if seen[roof] {
			t.Errorf("roof above door %d repeats another facility", x)
		}
		seen[roof] = true
	}
}
