package field

import "github.com/ryomak/gameboys/monster/battle"

// 出入り口の行き先は、相手の出入り口の1つ内側にする。引き返すと、元の側の出入り口の内側に戻る。
var maps = [mapCount]Map{
	Town: {
		rows: []string{
			"TTTTTTTTTTTTTTTTTTTT",
			"T..................T",
			"T..^^^^.^^^^.^^^^..T",
			"T..^^^^.^^^^.^^^^..T",
			"T..#DS#.#DR#.#DK#..T",
			"T...:..V.:..*.:..V.T",
			"T...::::::::::::::::",
			"T.*.::::::::::::::::",
			"T..^^^^..::.......*T",
			"T..^^^^..::..~~~~..T",
			"T..#DF#..::..~~~~..T",
			"T..::::::::..~~~~..T",
			"T..................T",
			"TTTTTTTTTTTTTTTTTTTT",
		},
		exits: []exit{
			{19, 6, Position{Grassland, 1, 9}},
			{19, 7, Position{Grassland, 1, 10}},
		},
		spots: []spot{
			{4, 4, ItemShop}, {5, 4, ItemShop},
			{9, 4, RestHouse}, {10, 4, RestHouse},
			{14, 4, StorageHouse}, {15, 4, StorageHouse},
			{4, 10, FusionHouse}, {5, 10, FusionHouse},
			{7, 5, TownGuide},
			{17, 5, GateGuide},
		},
	},
	Grassland: {
		rows: []string{
			"TTTTTTTTTTTTTTTTTTTTTTTTTTTTTT",
			"T......wwwwww.....TT.........T",
			"T..*..wwwwwwww....T...wwwww..T",
			"T.....wwwwwwww.......wwwwwww.T",
			"T......wwwwww....*...wwwwwww.T",
			"T.TT..........TT......wwwww..T",
			"T.TT...*......TT..::.....*...T",
			"T.................::.........T",
			"T.....::::::::::::::.........T",
			"::::::::::::::::::::..TT.....T",
			"::::::::...........:..TT.....T",
			"T......::..........::........T",
			"T.www..::...~~~~~...::::::...T",
			"T.wwww.::..~~~~~~~...:::::...T",
			"T.wwww.::..~~~~~~~......::...T",
			"T.wwww..:...~~~~~...wwwwwwww.T",
			"T..ww.*.............wwwwwwww.T",
			"T..........TT...*....wwwwww..T",
			"T....*.....TT................T",
			"TTTTTTTTTTTTTTTTTTTTTTTTTTTTTT",
		},
		exits: []exit{
			{0, 9, Position{Town, 18, 6}},
			{0, 10, Position{Town, 18, 7}},
		},
		// 種類は battle.GrasslandSpecies とそろえる。
		wilds: []wild{
			{species: &battle.Soyosuzume, minLevel: 2, maxLevel: 4, percent: 40},
			{species: &battle.Tsuchikoron, minLevel: 2, maxLevel: 4, percent: 30},
			{species: &battle.Watapoko, minLevel: 2, maxLevel: 3, percent: 30},
		},
	},
}
