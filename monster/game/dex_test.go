package game

import (
	"strconv"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/battle"
	"github.com/ryomak/gameboys/monster/font"
	"github.com/ryomak/gameboys/monster/fusion"
)

const startDex = 2

const (
	dexSpecies = iota
	dexFusions
)

// openDexPage は、歩いている g で START のメニューから図鑑を開き、page を選んだ状態にする。
func openDexPage(t *testing.T, g *Game, page int) {
	t.Helper()
	if g.scene != walkScene {
		t.Fatalf("scene = %d, want walking", g.scene)
	}
	play(t, g, pressStart, release)
	pick(t, g, startDex)
	pick(t, g, page)
}

// closeSheets は、開いている画面を B ですべて閉じる。
func closeSheets(t *testing.T, g *Game) {
	t.Helper()
	for g.scene == sheetScene {
		play(t, g, pressB, release)
	}
}

func shownItems(g *Game) []string {
	return g.sheets[len(g.sheets)-1].menu.Items
}

func TestDexShowsOnlyDiscoveredSpecies(t *testing.T) {
	g := newWalk(t)
	g.record = g.record.Find(&battle.Watapoko)
	openDexPage(t, g, dexSpecies)
	assertContains(t, asked(g), "2/"+strconv.Itoa(len(allSpecies)))
	if len(shownItems(g)) != len(allSpecies) {
		t.Fatalf("%d lines, want %d", len(shownItems(g)), len(allSpecies))
	}
	for i, s := range allSpecies {
		line := shownItems(g)[i]
		if s == &battle.Hidaneko || s == &battle.Watapoko {
			assertContains(t, line, s.Name, s.Element.Name())
			pick(t, g, i)
			if !g.sheets[len(g.sheets)-1].viewOnly() {
				t.Fatalf("%s: the details did not open", s.Name)
			}
			want := canvas.New()
			g.drawField(want)
			g.drawSpecies(want, s)
			if render(g) != want.Pix {
				t.Errorf("%s: the details are not shown", s.Name)
			}
			play(t, g, pressB, release)
			continue
		}
		if !strings.HasSuffix(line, "？") || strings.Contains(line, s.Name) || strings.Contains(line, s.Element.Name()) {
			t.Errorf("undiscovered %s is shown as %q", s.Name, line)
		}
		pick(t, g, i)
		told := hear(t, g)
		assertContains(t, told, "まだ見つけていない")
		if strings.Contains(told, s.Name) || g.sheets[len(g.sheets)-1].viewOnly() {
			t.Errorf("undiscovered %s is revealed", s.Name)
		}
	}
	closeSheets(t, g)
	if g.scene != walkScene {
		t.Error("B did not lead back to the map")
	}
}

func TestDexListsEachTriedPairOnce(t *testing.T) {
	g := visitFusion(t, breeders())
	for _, p := range []int{0, 1, 0, 0, no} {
		pick(t, g, p)
	}
	closeSheets(t, g)
	play(t, g, pressStart, release)
	pick(t, g, startDex)
	pick(t, g, dexFusions)
	assertContains(t, hear(t, g), "まだ合成を試していない")
	closeSheets(t, g)

	fuse := func(first, second int) {
		t.Helper()
		g.roster = breeders()
		play(t, g, pressA, release)
		for _, p := range []int{first, second, 0, 0, yes} {
			pick(t, g, p)
		}
		hear(t, g)
		closeSheets(t, g)
	}
	fuse(0, 1) // ヒダネコとワタポコ
	fuse(2, 0) // 順番を逆にした同じ組
	openDexPage(t, g, dexFusions)
	if got := shownItems(g); len(got) != 1 || got[0] != "ヒダネコ＋ワタポコ→モクヒツジ" {
		t.Fatalf("the list is %q", got)
	}
	assertContains(t, asked(g), "1件")
	closeSheets(t, g)

	fuse(3, 1) // ツチコロンとソヨスズメ
	openDexPage(t, g, dexFusions)
	if got := shownItems(g); len(got) != 2 || got[1] != "ツチコロン＋ソヨスズメ→スナフクロ" {
		t.Fatalf("the list is %q", got)
	}
	pick(t, g, 1)
	want := canvas.New()
	g.drawField(want)
	g.drawSpecies(want, &battle.Sunafukuro)
	if render(g) != want.Pix {
		t.Error("choosing a fusion does not show the child")
	}
}

func TestFullDexFitsAndEveryLineIsReachable(t *testing.T) {
	g := newWalk(t)
	g.record = fusion.Record{}
	for _, a := range allSpecies {
		for _, b := range allSpecies {
			g.record = g.record.Try(a, b)
		}
	}
	pairs := len(allSpecies) * (len(allSpecies) + 1) / 2
	for page, count := range map[int]int{dexSpecies: len(allSpecies), dexFusions: pairs} {
		openDexPage(t, g, page)
		s := g.sheets[len(g.sheets)-1]
		if len(s.menu.Items) != count {
			t.Fatalf("page %d has %d lines, want %d", page, len(s.menu.Items), count)
		}
		seen := map[[canvas.Width * canvas.Height]uint8]bool{}
		for i, item := range s.menu.Items {
			if at := g.sheets[len(g.sheets)-1].menu.Selected; at != i {
				t.Fatalf("page %d: at line %d, want %d", page, at, i)
			}
			seen[render(g)] = true
			if width := font.Font.Width(item); width > s.box.Width-22 {
				t.Errorf("%q is %d wide", item, width)
			}
			if pages := messageBox.Pages(&font.Font, s.prompt(i)); len(pages) != 1 {
				t.Errorf("the prompt has %d pages: %q", len(pages), pages)
			}
			play(t, g, pressDown, release)
		}
		if len(seen) != count {
			t.Errorf("page %d: %d different screens for %d lines", page, len(seen), count)
		}
		closeSheets(t, g)
	}
}

// 枠の内側の余白まで文字が出ていないことを、描いた画素で確かめる。
func TestSpeciesDetailsStayInsideTheFrame(t *testing.T) {
	const margin = 4
	g := newWalk(t)
	for _, s := range allSpecies {
		c := canvas.New()
		g.drawSpecies(c, s)
		for y := statusBox.Y + 1; y < statusBox.Y+statusBox.Height-1; y++ {
			for x := statusBox.X + 1; x < statusBox.X+statusBox.Width-1; x++ {
				inside := x >= statusBox.X+margin && x < statusBox.X+statusBox.Width-margin &&
					y >= statusBox.Y+margin && y < statusBox.Y+statusBox.Height-margin
				if !inside && c.Pix[y*canvas.Width+x] != colorWindow {
					t.Fatalf("%s: something is drawn at (%d, %d)", s.Name, x, y)
				}
			}
		}
		if got := strings.Join(descriptionLines(s), ""); got != s.Description {
			t.Errorf("%s: the description is %q", s.Name, got)
		}
	}
}
