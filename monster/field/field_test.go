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

func TestTallGrassGivesMonstersOfTheTableOfItsMap(t *testing.T) {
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

func TestNoEncounterOutsideTallGrass(t *testing.T) {
	for name, w := range map[string]Walker{
		"town":             at(Town, 9, 7, Down),
		"grassland path":   at(Grassland, 3, 9, Down),
		"grassland ground": at(Grassland, 8, 7, Down),
		"grassland flower": at(Grassland, 7, 6, Down),
		"forest path":      at(Forest, 3, 9, Down),
		"forest floor":     at(Forest, 3, 8, Down),
		"forest mushroom":  at(Forest, 5, 13, Down),
	} {
		if met, _ := pace(w, Right, Left, 5000); len(met) != 0 {
			t.Errorf("%s: met %d monsters", name, len(met))
		}
	}
}

func TestEveryWildSpeciesLivesInExactlyItsArea(t *testing.T) {
	for name, tt := range map[string]struct {
		area MapID
		want []*battle.Species
	}{
		"grassland": {Grassland, battle.GrasslandSpecies[:]},
		"forest":    {Forest, append(battle.ForestSpecies[:], battle.Starters[:]...)},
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

func TestForestMonstersAreAlwaysStrongerThanGrasslandOnes(t *testing.T) {
	highest := 0
	for _, w := range Grassland.Get().wilds {
		highest = max(highest, w.maxLevel)
	}
	for _, w := range Forest.Get().wilds {
		if w.minLevel <= highest {
			t.Errorf("%s appears from Lv%d in the forest, want above Lv%d", w.species.Name, w.minLevel, highest)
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
	for _, want := range []Spot{RestHouse, ItemShop, StorageHouse, FusionHouse, TownGuide, GateGuide} {
		if !reached[want] {
			t.Errorf("spot %d cannot be examined", want)
		}
	}
}
