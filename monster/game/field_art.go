package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// fieldArt は、マップの画面で使う絵。
type fieldArt struct {
	maps     [field.MapCount]mapTiles
	trees    [treeShapeCount]canvas.Image
	hero     [field.DirectionCount]canvas.Image
	steps    [field.DirectionCount][2]canvas.Image
	villager canvas.Image
	behind   canvas.Image // 木の奥にいる主人公を描くたびに使い回す
}

func newFieldArt() *fieldArt {
	art := &fieldArt{trees: newTrees()}
	art.villager = villagerDrawing().image()
	art.maps = newMapTiles(&art.trees, &art.villager)
	art.hero[field.Down] = person(hat + face + jacket + boots).image()
	art.hero[field.Up] = person(hat + back + pack + boots).image()
	art.hero[field.Right] = person(profile + sideJacket + sideBoots).image()
	art.hero[field.Left] = mirrored(art.hero[field.Right])
	art.steps[field.Down] = [2]canvas.Image{
		person(hat + face + jacket + stride).image(),
		person(hat + face + jacket + otherStride).image(),
	}
	art.steps[field.Up] = [2]canvas.Image{
		person(hat + back + pack + stride).image(),
		person(hat + back + pack + otherStride).image(),
	}
	art.steps[field.Right] = [2]canvas.Image{
		person(profile + armBack + sideForward).image(),
		person(profile + armForward + sideBack).image(),
	}
	for i, img := range art.steps[field.Right] {
		art.steps[field.Left][i] = mirrored(img)
	}
	art.behind = art.hero[field.Down]
	art.behind.Pix = make([]uint8, len(art.behind.Pix))
	return art
}

func mirrored(img canvas.Image) canvas.Image {
	img.Pix = append([]uint8(nil), img.Pix...)
	mirror(img)
	return img
}

func (a *fieldArt) heroFrame(d field.Direction, left int) *canvas.Image {
	switch left {
	case 3 * canvas.TileSize / 4:
		return &a.steps[d][0]
	case canvas.TileSize / 4:
		return &a.steps[d][1]
	}
	return &a.hero[d]
}

// newTerrains は、地形ごとの絵を返す。
func newTerrains() [field.TileCount]terrain {
	return [field.TileCount]terrain{
		field.Ground: {patterns: grassPatterns()},
		field.Path:   {patterns: pathPatterns(), edge: &edge{sides: pathSides(), corner: pathCorner(), meets: grassy}},
		field.Flower: {patterns: grassPatterns(), object: flowerDrawing()},
		field.TallGrass: {patterns: tallGrassPatterns(), edge: &edge{
			sides: tallGrassSides(), corner: tallGrassCorner(),
			meets: func(t field.Tile) bool { return t != field.TallGrass },
		}},
		field.Tree:                 {patterns: grassPatterns()[:1]}, // 木の重なりとの組み合わせで絵が増え、EWRAM と起動時間を使うので、1種類に絞る
		field.Water:                {patterns: waterPatterns(), edge: &edge{sides: waterSides(), corner: waterCorner(), meets: grassy}},
		field.Roof:                 {patterns: []drawing{roofDrawing()}},
		field.Wall:                 {patterns: []drawing{wallDrawing()}},
		field.Door:                 {patterns: []drawing{doorDrawing()}},
		field.RestSign:             {patterns: []drawing{restSignDrawing()}},
		field.ShopSign:             {patterns: []drawing{shopSignDrawing()}},
		field.StorageSign:          {patterns: []drawing{storageSignDrawing()}},
		field.FusionSign:           {patterns: []drawing{fusionSignDrawing()}},
		field.Villager:             {patterns: grassPatterns()},
		field.ForestFloor:          {patterns: []drawing{forestFloorDrawing()}},
		field.Fern:                 {patterns: []drawing{fernDrawing()}},
		field.Mushroom:             {patterns: []drawing{mushroomDrawing()}},
		field.Conifer:              {patterns: []drawing{coniferDrawing()}},
		field.Stump:                {patterns: []drawing{stumpDrawing()}},
		field.CaveMouth:            {patterns: []drawing{caveMouthDrawing()}},
		field.CaveFloor:            {patterns: []drawing{caveFloorDrawing()}},
		field.GlowMoss:             {patterns: []drawing{glowMossDrawing()}},
		field.CaveWall:             {patterns: []drawing{caveWallDrawing()}},
		field.Stalagmite:           {patterns: []drawing{stalagmiteDrawing()}},
		field.Crystal:              {patterns: []drawing{crystalDrawing()}},
		field.GrasslandRivalFigure: {patterns: grassPatterns(), object: grasslandRivalFigureDrawing()},
		field.ForestRivalFigure:    {patterns: []drawing{forestRivalFigureDrawing()}},
		field.CaveRivalFigure:      {patterns: []drawing{caveRivalFigureDrawing()}},
		field.HallFloor:            {patterns: []drawing{hallFloorDrawing()}},
		field.Carpet:               {patterns: []drawing{carpetDrawing()}},
		field.HallWall:             {patterns: []drawing{hallWallDrawing()}},
		field.Pillar:               {patterns: []drawing{pillarDrawing()}},
		field.ChampionFigure:       {patterns: []drawing{championFigureDrawing()}},
	}
}

// grassy は、草の模様を地にして描く地形かを返す。
func grassy(t field.Tile) bool {
	switch t {
	case field.Ground, field.Flower, field.TallGrass, field.Tree, field.Villager, field.GrasslandRivalFigure:
		return true
	}
	return false
}
