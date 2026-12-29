package field

import (
	"testing"

	"github.com/ryomak/gameboys/common/math"
	"github.com/ryomak/gameboys/monster/battle"
)

func at(id MapID, x, y int, facing Direction) Walker {
	return Walker{Position: Position{Map: id, X: x, Y: y}, Facing: facing}
}

func TestMapsAreRectanglesClosedExceptAtExits(t *testing.T) {
	for id := MapID(0); id < MapCount; id++ {
		m := id.Get()
		width, height := m.Size()
		if width < 15 || height < 10 {
			t.Errorf("map %d is %dx%d, smaller than the 15x10 screen", id, width, height)
		}
		for y, row := range m.rows {
			if len(row) != width {
				t.Fatalf("map %d row %d has %d cells, want %d", id, y, len(row), width)
			}
			for x := range row {
				if m.At(x, y) >= TileCount {
					t.Errorf("map %d (%d, %d): unknown symbol %q", id, x, y, row[x])
				}
				edge := x == 0 || y == 0 || x == width-1 || y == height-1
				if _, exit := m.exitAt(x, y); m.At(x, y).Walkable() && edge != exit {
					t.Errorf("map %d (%d, %d): on the edge = %v, exit = %v", id, x, y, edge, exit)
				}
			}
		}
	}
}

func TestStepMovesOneCellOrOnlyTurns(t *testing.T) {
	for name, tt := range map[string]struct {
		from  Walker
		to    Direction
		want  Position
		moved bool
	}{
		"down":  {at(Town, 9, 7, Up), Down, Position{Town, 9, 8}, true},
		"up":    {at(Town, 9, 7, Down), Up, Position{Town, 9, 6}, true},
		"left":  {at(Town, 9, 7, Down), Left, Position{Town, 8, 7}, true},
		"right": {at(Town, 9, 7, Down), Right, Position{Town, 10, 7}, true},
		"tree":  {at(Town, 1, 1, Down), Up, Position{Town, 1, 1}, false},
		"water": {at(Town, 12, 9, Down), Right, Position{Town, 12, 9}, false},
		"wall":  {at(Town, 3, 5, Down), Up, Position{Town, 3, 5}, false},
		"door":  {at(Town, 4, 5, Down), Up, Position{Town, 4, 5}, false},
		"roof":  {at(Town, 2, 2, Down), Right, Position{Town, 2, 2}, false},
		"edge":  {at(Town, 19, 6, Down), Right, Position{Town, 19, 6}, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, moved := tt.from.Step(tt.to)
			if got.Position != tt.want || moved != tt.moved || got.Facing != tt.to {
				t.Errorf("Step(%d) = %+v, %v, want %+v facing %d, %v", tt.to, got, moved, tt.want, tt.to, tt.moved)
			}
		})
	}
}

func TestExitsLeadToTheOtherSideAndBack(t *testing.T) {
	rng := math.NewSource(1)
	for name, tt := range map[string]struct {
		from      Walker
		out, back Direction
		want      Position
	}{
		"town north lane":      {at(Town, 18, 6, Down), Right, Left, Position{Grassland, 1, 9}},
		"town south lane":      {at(Town, 18, 7, Down), Right, Left, Position{Grassland, 1, 10}},
		"grassland north lane": {at(Grassland, 1, 9, Down), Left, Right, Position{Town, 18, 6}},
		"grassland south lane": {at(Grassland, 1, 10, Down), Left, Right, Position{Town, 18, 7}},
		"to forest north lane": {at(Grassland, 28, 12, Down), Right, Left, Position{Forest, 1, 9}},
		"to forest south lane": {at(Grassland, 28, 13, Down), Right, Left, Position{Forest, 1, 10}},
		"forest north lane":    {at(Forest, 1, 9, Down), Left, Right, Position{Grassland, 28, 12}},
		"forest south lane":    {at(Forest, 1, 10, Down), Left, Right, Position{Grassland, 28, 13}},
		"to cave west lane":    {at(Forest, 23, 1, Down), Up, Down, Position{Cave, 11, 18}},
		"to cave east lane":    {at(Forest, 24, 1, Down), Up, Down, Position{Cave, 12, 18}},
		"cave west lane":       {at(Cave, 11, 18, Down), Down, Up, Position{Forest, 23, 1}},
		"cave east lane":       {at(Cave, 12, 18, Down), Down, Up, Position{Forest, 24, 1}},
		"tower north lane":     {at(Town, 1, 6, Down), Left, Right, Position{Tower, 13, 6}},
		"tower south lane":     {at(Town, 1, 7, Down), Left, Right, Position{Tower, 13, 7}},
		"hall gate":            {at(Town, 12, 1, Down), Up, Down, Position{Hall, 7, 10}},
	} {
		t.Run(name, func(t *testing.T) {
			w := tt.from
			for _, leg := range []struct {
				d    Direction
				want Position
			}{{tt.out, tt.want}, {tt.back, tt.from.Position}} {
				w, _ = w.Step(leg.d)
				w, _, _ = w.Arrive(rng)
				if w.Position != leg.want {
					t.Fatalf("after %d: at %+v, want %+v", leg.d, w.Position, leg.want)
				}
			}
		})
	}
}

// pace は、2マスの間を steps 歩だけ往復し、出会った個体と、出会うまでの歩数を返す。
func pace(w Walker, d, back Direction, steps int) (met []battle.Monster, gaps []int) {
	rng := math.NewSource(3)
	gap := 0
	for i := 0; i < steps; i++ {
		w, _ = w.Step(d)
		d, back = back, d
		var m battle.Monster
		var ok bool
		w, m, ok = w.Arrive(rng)
		gap++
		if ok {
			met, gaps = append(met, m), append(gaps, gap)
			gap = 0
		}
	}
	return met, gaps
}

func TestWildCellsGiveMonstersOfTheTableOfItsMap(t *testing.T) {
	type row struct{ minLevel, maxLevel, percent int }
	for name, tt := range map[string]struct {
		from Walker
		want map[*battle.Species]row
	}{
		"grassland": {at(Grassland, 8, 3, Down), map[*battle.Species]row{
			&battle.Soyosuzume: {2, 4, 40}, &battle.Tsuchikoron: {2, 4, 30}, &battle.Watapoko: {2, 3, 30},
		}},
		"forest": {at(Forest, 9, 2, Down), map[*battle.Species]row{
			&battle.Akarimushi: {5, 7, 17}, &battle.Kasagaeru: {5, 7, 17}, &battle.Soramonga: {5, 7, 16},
			&battle.Nehorimogu: {6, 8, 16}, &battle.Nemuridake: {5, 7, 16},
			&battle.Hidaneko: {5, 7, 6}, &battle.Shizukurage: {5, 7, 6}, &battle.Tsutamaru: {5, 7, 6},
		}},
		"tower": {at(Tower, 2, 4, Down), map[*battle.Species]row{
			&battle.Hoshigitsune: {19, 22, 25}, &battle.Tsukiusagi: {19, 22, 25}, &battle.Hoshimuri: {19, 22, 25},
			&battle.Tsuyuimori: {19, 22, 15}, &battle.Kokedaruma: {19, 22, 10},
		}},
		"cave": {at(Cave, 9, 13, Down), map[*battle.Species]row{
			&battle.Kodamamori: {9, 11, 24}, &battle.Tsuyuimori: {9, 11, 20}, &battle.Kokedaruma: {9, 11, 20},
			&battle.Hiuchigame: {10, 12, 18}, &battle.Kirayadori: {10, 12, 18},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			met, gaps := pace(tt.from, Right, Left, 60000)
			levels, count := map[*battle.Species]map[int]bool{}, map[*battle.Species]int{}
			for _, m := range met {
				want, ok := tt.want[m.Species]
				if !ok || m.Level < want.minLevel || m.Level > want.maxLevel {
					t.Fatalf("met %s Lv%d, which is not in the table", m.Species.Name, m.Level)
				}
				if m.HP == 0 || m.HP != m.Stats.MaxHP {
					t.Fatalf("met %s with HP %d/%d", m.Species.Name, m.HP, m.Stats.MaxHP)
				}
				if levels[m.Species] == nil {
					levels[m.Species] = map[int]bool{}
				}
				levels[m.Species][m.Level] = true
				count[m.Species]++
			}
			for s, want := range tt.want {
				if all := want.maxLevel - want.minLevel + 1; len(levels[s]) != all {
					t.Errorf("met %s at %d levels, want all %d", s.Name, len(levels[s]), all)
				}
				if got := count[s] * 100 / len(met); got < want.percent-4 || got > want.percent+4 {
					t.Errorf("%s is %d%% of encounters, want about %d%%", s.Name, got, want.percent)
				}
			}
			for _, gap := range gaps[1:] {
				if gap <= 4 {
					t.Fatalf("met again after %d steps, want 4 calm steps first", gap)
				}
			}
		})
	}
}

func TestNoEncounterOnSafeCells(t *testing.T) {
	for name, w := range map[string]Walker{
		"town":             at(Town, 9, 7, Down),
		"grassland path":   at(Grassland, 3, 9, Down),
		"grassland ground": at(Grassland, 8, 7, Down),
		"grassland flower": at(Grassland, 7, 6, Down),
		"hall":             at(Hall, 4, 6, Down),
		"hall carpet":      at(Hall, 7, 6, Down),
		"forest path":      at(Forest, 3, 9, Down),
		"forest floor":     at(Forest, 3, 8, Down),
		"forest mushroom":  at(Forest, 5, 13, Down),
	} {
		if met, _ := pace(w, Right, Left, 5000); len(met) != 0 {
			t.Errorf("%s: met %d monsters", name, len(met))
		}
	}
}

func TestEveryWalkableCaveCellHidesMonsters(t *testing.T) {
	m := Cave.Get()
	width, height := m.Size()
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if _, exit := m.exitAt(x, y); exit || !m.At(x, y).Walkable() {
				continue
			}
			rng, met := math.NewSource(1), false
			for i := 0; i < 1000 && !met; i++ {
				_, _, met = at(Cave, x, y, Down).Arrive(rng)
			}
			if !met {
				t.Errorf("(%d, %d): met nobody in 1000 arrivals", x, y)
			}
		}
	}
}

// 洞窟は避けて歩ける床がないので、草むらより間を空ける。
func TestCaveEncountersAreRarerThanThoseInTallGrass(t *testing.T) {
	const steps = 60000
	average := func(w Walker) int {
		met, _ := pace(w, Right, Left, steps)
		return steps / len(met)
	}
	grass, cave := average(at(Grassland, 8, 3, Down)), average(at(Cave, 9, 13, Down))
	if cave < grass*3/2 || cave > 30 {
		t.Errorf("met every %d steps in the cave and every %d in tall grass", cave, grass)
	}
}

func TestAreasTogetherHaveExactlyNineteenWildSpecies(t *testing.T) {
	wild := map[*battle.Species]bool{}
	for id := MapID(0); id < MapCount; id++ {
		for _, w := range id.Get().wilds {
			wild[w.species] = true
		}
	}
	if len(wild) != 19 {
		t.Errorf("%d species appear in the wild, want 19", len(wild))
	}
	for _, s := range battle.FusionSpecies {
		if wild[s] {
			t.Errorf("%s is only for fusion but appears in the wild", s.Name)
		}
	}
}

func TestEachAreaHasItsExpectedWildSpecies(t *testing.T) {
	for name, tt := range map[string]struct {
		area MapID
		want []*battle.Species
	}{
		"grassland": {Grassland, battle.GrasslandSpecies[:]},
		"forest":    {Forest, append(battle.ForestSpecies[:], battle.Starters[:]...)},
		"cave":      {Cave, battle.CaveSpecies[:]},
		"tower":     {Tower, append(battle.TowerSpecies[:], &battle.Tsuyuimori, &battle.Kokedaruma)},
	} {
		percent, total := map[*battle.Species]int{}, 0
		for _, w := range tt.area.Get().wilds {
			percent[w.species] += w.percent
			total += w.percent
		}
		if total != 100 {
			t.Errorf("%s: the table adds up to %d%%, want 100%%", name, total)
		}
		for _, s := range tt.want {
			if percent[s] <= 0 {
				t.Errorf("%s: %s never appears", name, s.Name)
			}
			delete(percent, s)
		}
		for s := range percent {
			t.Errorf("%s: %s should not appear", name, s.Name)
		}
	}
}

func TestEachAreaIsAlwaysStrongerThanTheOneBefore(t *testing.T) {
	areas := []MapID{Grassland, Forest, Cave, Tower}
	for i, area := range areas[1:] {
		highest := 0
		for _, w := range areas[i].Get().wilds {
			highest = max(highest, w.maxLevel)
		}
		for _, w := range area.Get().wilds {
			if w.minLevel <= highest {
				t.Errorf("%s appears from Lv%d on map %d, want above Lv%d", w.species.Name, w.minLevel, area, highest)
			}
		}
	}
}

// 野生は最初の技だけを持つので、出会うレベルまでに覚える技があると、捕まえても覚えられない。
func TestCaveMonstersCanStillLearnEveryLesson(t *testing.T) {
	for _, w := range Cave.Get().wilds {
		if missed := w.species.MovesLearned(0, w.maxLevel); len(missed) != 0 {
			t.Errorf("%s at Lv%d has already missed %+v", w.species.Name, w.maxLevel, missed)
		}
	}
}

// reachable は、町の開始位置から歩いて行けるマスと、調べられる場所を返す。
func reachable() (cells map[Position]bool, spots map[Spot]bool) {
	cells, spots = map[Position]bool{}, map[Spot]bool{}
	rng := math.NewSource(1)
	queue := []Position{Start().Position}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if cells[p] {
			continue
		}
		cells[p] = true
		for d := Down; d < DirectionCount; d++ {
			next, moved := Walker{Position: p}.Step(d)
			if !moved {
				spots[next.Ahead()] = true
				continue
			}
			next, _, _ = next.Arrive(rng)
			queue = append(queue, next.Position)
		}
	}
	return cells, spots
}

func TestEveryWalkableCellCanBeReachedFromTheStart(t *testing.T) {
	cells, _ := reachable()
	for id := MapID(0); id < MapCount; id++ {
		m := id.Get()
		width, height := m.Size()
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				_, exit := m.exitAt(x, y)
				if m.At(x, y).Walkable() && !exit && !cells[Position{id, x, y}] {
					t.Errorf("map %d (%d, %d) cannot be reached", id, x, y)
				}
			}
		}
	}
}

func TestEverySpotCanBeExaminedFromTheRoad(t *testing.T) {
	_, reached := reachable()
	for _, want := range []Spot{RestHouse, ItemShop, StorageHouse, FusionHouse, TownGuide, GateGuide, GrasslandRival, ForestRival, CaveRival, HallChampion} {
		if !reached[want] {
			t.Errorf("spot %d cannot be examined", want)
		}
	}
}

func TestStandableOnlyOnWalkableCellsInsideTheMaps(t *testing.T) {
	for name, tt := range map[string]struct {
		at   Position
		want bool
	}{
		"start":        {Start().Position, true},
		"cave floor":   {Position{Cave, 11, 18}, true},
		"tree":         {Position{Town, 0, 0}, false},
		"person":       {Position{Town, 7, 5}, false},
		"exit":         {Position{Town, 19, 6}, false},
		"right of map": {Position{Town, 20, 6}, false},
		"below map":    {Position{Town, 9, 14}, false},
		"negative":     {Position{Town, -1, 6}, false},
		"unknown map":  {Position{MapCount, 1, 1}, false},
	} {
		if got := tt.at.Standable(); got != tt.want {
			t.Errorf("%s: %+v.Standable() = %v, want %v", name, tt.at, got, tt.want)
		}
	}
}

func TestTowerFloorHasCaveEncounterRate(t *testing.T) {
	cells, _ := reachable()
	if !cells[Position{Tower, 3, 2}] {
		t.Fatal("cannot reach the back room")
	}
	for p := range cells {
		if p.Map == Tower && Tower.Get().At(p.X, p.Y).encounterPercent() != CaveFloor.encounterPercent() {
			t.Errorf("unexpected encounter rate at %+v", p)
		}
	}
}
