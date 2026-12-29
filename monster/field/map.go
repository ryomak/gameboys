// Package field は、マス目のマップと、その上の移動、野生のモンスターとの出会いを決める。
// 描画にもハードウェアにも依存しない。
package field

// Tile は、1マスの地形。
type Tile uint8

const (
	Ground Tile = iota
	Path
	Flower
	TallGrass // 野生のモンスターに出会う
	Tree
	Water
	Roof
	Wall
	Door
	RestSign
	ShopSign
	StorageSign
	FusionSign
	Villager
	ForestFloor
	Fern // 森の草むら。野生のモンスターに出会う
	Mushroom
	Conifer
	Stump
	CaveMouth
	CaveFloor // 洞窟の床。野生のモンスターに出会う
	GlowMoss  // 光るコケの生えた床。野生のモンスターに出会う
	CaveWall
	Stalagmite
	Crystal
	GrasslandRivalFigure
	ForestRivalFigure
	CaveRivalFigure
	HallFloor
	Carpet
	HallWall
	Pillar
	ChampionFigure
	TowerFloor
	TowerWall
	TowerWindow
	YomiFigure
	TileCount
)

// Walkable は、入れるマスかを返す。
func (t Tile) Walkable() bool {
	switch t {
	case Ground, Path, Flower, TallGrass, ForestFloor, Fern, Mushroom, CaveMouth, CaveFloor, GlowMoss,
		HallFloor, Carpet, TowerFloor:
		return true
	}
	return false
}

// encounterPercent は、1歩入ったときに野生のモンスターに出会う確率を返す。
// 洞窟と星の塔は避けて歩ける床がないので、草むらより低くする。
func (t Tile) encounterPercent() int {
	switch t {
	case TallGrass, Fern:
		return 12
	case CaveFloor, GlowMoss, TowerFloor:
		return 5
	}
	return 0
}

// MapID はマップの番号。
type MapID uint8

const (
	Town MapID = iota
	Grassland
	Forest
	Cave
	Hall  // 王者の間
	Tower // 星の塔
	MapCount
)

// Position は、マップの中の1マス。左上が (0, 0)。
type Position struct {
	Map  MapID
	X, Y int
}

// Map は1つのマップ。
type Map struct {
	rows  []string // 1文字が1マス。文字の意味は tileOf にある
	exits []exit
	spots []spot // 調べると何かが起きるマス
	wilds []wild // 出現表
}

// exit は出入り口。(x, y) に入ると to に移る。
type exit struct {
	x, y int
	to   Position
}

// Spot は、調べると起きることの種類。
type Spot uint8

const (
	NoSpot         Spot = iota
	RestHouse           // 手持ちを回復する
	ItemShop            // 道具を買う
	StorageHouse        // モンスターを預ける
	FusionHouse         // モンスターを合成する
	TownGuide           // 町の施設の案内
	GateGuide           // 草原、森、洞窟の案内
	GrasslandRival      // ライバルと話して戦う
	ForestRival
	CaveRival
	HallChampion // 王者と話して戦う
	TowerTowa
	TowerYomi
)

// spot は、(x, y) を調べると kind が起きることを表す。
type spot struct {
	x, y int
	kind Spot
}

// Get は id のマップを返す。
func (id MapID) Get() *Map {
	return &maps[id]
}

// Size は、横と縦のマスの数を返す。
func (m *Map) Size() (width, height int) {
	return len(m.rows[0]), len(m.rows)
}

// At は (x, y) の地形を返す。マップの外は、入れない地形として返す。
func (m *Map) At(x, y int) Tile {
	width, height := m.Size()
	if x < 0 || x >= width || y < 0 || y >= height {
		return Tree
	}
	return tileOf(m.rows[y][x])
}

// tileOf は、マップの文字が表す地形を返す。知らない文字には、どの地形でもない TileCount を返す。
func tileOf(symbol byte) Tile {
	switch symbol {
	case '.':
		return Ground
	case ':':
		return Path
	case '*':
		return Flower
	case 'w':
		return TallGrass
	case 'T':
		return Tree
	case '~':
		return Water
	case '^':
		return Roof
	case '#':
		return Wall
	case 'D':
		return Door
	case 'R':
		return RestSign
	case 'S':
		return ShopSign
	case 'K':
		return StorageSign
	case 'F':
		return FusionSign
	case 'V':
		return Villager
	case ',':
		return ForestFloor
	case 'f':
		return Fern
	case 'm':
		return Mushroom
	case 'C':
		return Conifer
	case 'U':
		return Stump
	case 'O':
		return CaveMouth
	case '_':
		return CaveFloor
	case 'i':
		return GlowMoss
	case 'X':
		return CaveWall
	case 'A':
		return Stalagmite
	case 'Z':
		return Crystal
	case '1':
		return GrasslandRivalFigure
	case '2':
		return ForestRivalFigure
	case '3':
		return CaveRivalFigure
	case '-':
		return HallFloor
	case '|':
		return Carpet
	case 'H':
		return HallWall
	case 'I':
		return Pillar
	case '=':
		return TowerFloor
	case 'B':
		return TowerWall
	case 'W':
		return TowerWindow
	case '5':
		return YomiFigure
	case '4':
		return ChampionFigure
	}
	return TileCount
}

// exitAt は、(x, y) が出入り口なら行き先を返す。
func (m *Map) exitAt(x, y int) (to Position, ok bool) {
	for _, e := range m.exits {
		if e.x == x && e.y == y {
			return e.to, true
		}
	}
	return Position{}, false
}

func (m *Map) spotAt(x, y int) Spot {
	for _, s := range m.spots {
		if s.x == x && s.y == y {
			return s.kind
		}
	}
	return NoSpot
}

// Standable は、主人公が立ち止まれるマスかを返す。
// 出入り口は、入るとすぐに行き先へ移るので、立ち止まれない。
func (p Position) Standable() bool {
	if p.Map >= MapCount {
		return false
	}
	m := p.Map.Get()
	_, exit := m.exitAt(p.X, p.Y)
	return m.At(p.X, p.Y).Walkable() && !exit
}
