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
	for id := MapID(0); id < mapCount; id++ {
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

func TestTallGrassGivesMonstersOfTheGrasslandTable(t *testing.T) {
	levels := map[*battle.Species][2]int{
		&battle.Soyosuzume: {2, 4}, &battle.Tsuchikoron: {2, 4}, &battle.Watapoko: {2, 3},
	}
	percent := map[*battle.Species]int{&battle.Soyosuzume: 40, &battle.Tsuchikoron: 30, &battle.Watapoko: 30}

	met, gaps := pace(at(Grassland, 8, 3, Down), Right, Left, 60000)
	type kind struct {
		species *battle.Species
		level   int
	}
	kinds, species := map[kind]bool{}, map[*battle.Species]int{}
	for _, m := range met {
		allowed, ok := levels[m.Species]
		if !ok || m.Level < allowed[0] || m.Level > allowed[1] {
			t.Fatalf("met %s Lv%d, which is not in the table", m.Species.Name, m.Level)
		}
		if m.HP == 0 || m.HP != m.Stats.MaxHP {
			t.Fatalf("met %s with HP %d/%d", m.Species.Name, m.HP, m.Stats.MaxHP)
		}
		kinds[kind{m.Species, m.Level}] = true
		species[m.Species]++
	}
	if len(kinds) != 8 {
		t.Errorf("met %d combinations of species and level, want all 8", len(kinds))
	}
	for s, want := range percent {
		if got := species[s] * 100 / len(met); got < want-4 || got > want+4 {
			t.Errorf("%s is %d%% of encounters, want about %d%%", s.Name, got, want)
		}
	}
	for _, gap := range gaps[1:] {
		if gap <= 4 {
			t.Fatalf("met again after %d steps, want 4 calm steps first", gap)
		}
	}
}

func TestNoEncounterOutsideTallGrass(t *testing.T) {
	for name, w := range map[string]Walker{
		"town":             at(Town, 9, 7, Down),
		"grassland path":   at(Grassland, 3, 9, Down),
		"grassland ground": at(Grassland, 8, 7, Down),
		"grassland flower": at(Grassland, 7, 6, Down),
	} {
		if met, _ := pace(w, Right, Left, 5000); len(met) != 0 {
			t.Errorf("%s: met %d monsters", name, len(met))
		}
	}
}

func TestGrasslandTableHasExactlyTheGrasslandSpecies(t *testing.T) {
	inTable := map[*battle.Species]bool{}
	for _, w := range Grassland.Get().wilds {
		inTable[w.species] = true
	}
	for _, s := range battle.GrasslandSpecies {
		if !inTable[s] {
			t.Errorf("%s is in battle.GrasslandSpecies but not in the table", s.Name)
		}
		delete(inTable, s)
	}
	for s := range inTable {
		t.Errorf("%s is in the table but not in battle.GrasslandSpecies", s.Name)
	}
}

func TestEverySpotCanBeExaminedFromTheRoad(t *testing.T) {
	reached := map[Spot]bool{}
	seen := map[Position]bool{}
	queue := []Position{Start().Position}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if seen[p] {
			continue
		}
		seen[p] = true
		for d := Down; d < DirectionCount; d++ {
			next, moved := Walker{Position: p}.Step(d)
			if !moved {
				reached[next.Ahead()] = true
				continue
			}
			queue = append(queue, next.Position)
		}
	}
	for _, want := range []Spot{RestHouse, ItemShop, StorageHouse, FusionHouse, TownGuide, GateGuide} {
		if !reached[want] {
			t.Errorf("spot %d cannot be examined", want)
		}
	}
}
