package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

// fieldArt は、マップの画面で使う絵。
type fieldArt struct {
	tiles [field.TileCount]canvas.Tile
	hero  [field.DirectionCount]canvas.Image
}

// newFieldArt は、文字で書いた絵を色番号に直す。
//
// 絵を文字列の定数で持ち、起動時に直すのは、IWRAM を使わないため。
// 文字列は ROM に、直した結果はヒープ（EWRAM）に置かれる。
func newFieldArt() *fieldArt {
	art := &fieldArt{}
	for i, drawing := range tileDrawings {
		art.tiles[i] = canvas.NewTile(pixels(drawing))
	}
	right := pixels(heroRight)
	art.hero = [field.DirectionCount]canvas.Image{
		field.Down:  heroImage(pixels(heroDown)),
		field.Up:    heroImage(pixels(heroUp)),
		field.Left:  heroImage(mirrored(right, canvas.TileSize)),
		field.Right: heroImage(right),
	}
	return art
}

func heroImage(pix []uint8) canvas.Image {
	return canvas.Image{Width: canvas.TileSize, Height: canvas.TileSize, Transparent: colorNone, Pix: pix}
}

func pixels(drawing string) []uint8 {
	pix := make([]uint8, len(drawing))
	for i := range pix {
		pix[i] = colorOf(drawing[i])
	}
	return pix
}

// mirrored は、横幅が width の絵を左右に返す。
func mirrored(pix []uint8, width int) []uint8 {
	flipped := make([]uint8, len(pix))
	for i := range pix {
		flipped[i] = pix[i-i%width+width-1-i%width]
	}
	return flipped
}

func colorOf(symbol byte) uint8 {
	switch symbol {
	case 'g':
		return colorGrass
	case 'G':
		return colorTuft
	case 'p':
		return colorPath
	case 'P':
		return colorPebble
	case 'w':
		return colorWater
	case 'W':
		return colorWave
	case 't':
		return colorTrunk
	case 'r':
		return colorRoof
	case 'R':
		return colorRoofLine
	case 'c':
		return colorWall
	case 'f':
		return colorPetal
	case 's':
		return colorSkin
	case 'h':
		return colorHair
	case 'u':
		return colorShirt
	case 'y':
		return colorHat
	case 'k':
		return colorOutline
	case 'e':
		return colorEye
	case 'o':
		return colorOrange
	case 'O':
		return colorRust
	case 'v':
		return colorFlame
	case 'b':
		return colorDeepWater
	case 'm':
		return colorMint
	case 'M':
		return colorTeal
	case 'd':
		return colorShell
	case 'q':
		return colorMoss
	case 'Q':
		return colorPine
	case 'l':
		return colorLilac
	case 'L':
		return colorViolet
	case 'a':
		return colorCaveFloor
	case 'A':
		return colorCaveShade
	case 'n':
		return colorRock
	case 'N':
		return colorDeepRock
	case 'x':
		return colorCrystal
	}
	return colorNone
}

var tileDrawings = [field.TileCount]string{
	field.Ground: "" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"gggGgggggggggggg" +
		"ggggGgGggggggggg" +
		"gggggGgggggggggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"ggggggggggGggggg" +
		"gggggggggggGgGgg" +
		"ggggggggggggGggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg" +
		"gggggggggggggggg",
	field.Path: "" +
		"pppppppppppppppp" +
		"pppppppppppppppp" +
		"ppPPpppppppppppp" +
		"pppppppppppppppp" +
		"pppppppppppPpppp" +
		"pppppppppppppppp" +
		"pppppppppppppppp" +
		"pppppPpppppppppp" +
		"pppppppppppppppp" +
		"pppppppppppppPPp" +
		"pppppppppppppppp" +
		"pppppppppppppppp" +
		"pppPpppppppppppp" +
		"ppppppppPPpppppp" +
		"pppppppppppppppp" +
		"pppppppppppppppp",
	field.Flower: "" +
		"gggggggggggggggg" +
		"gggffggggggggggg" +
		"ggfyyfgggggggggg" +
		"ggfyyfgggggggggg" +
		"gggffggggggggggg" +
		"gggGgggggggffggg" +
		"gggGGgggggfyyfgg" +
		"gggGggggggfyyfgg" +
		"gggggggggggffggg" +
		"ggggggggggggGggg" +
		"gggggffggggGGggg" +
		"ggggfyyfggggGggg" +
		"ggggfyyfgggggggg" +
		"gggggffggggggggg" +
		"gggggGgggggggggg" +
		"gggggGGggggggggg",
	field.TallGrass: "" +
		"gggGggggggggGggg" +
		"gGgGgGgggGggGggG" +
		"gGGGgGgggGGgGgGG" +
		"ggGGGGggggGGGGGg" +
		"GgGGGgGgGgGGGGgg" +
		"GGgGGGGgGGgGGgGG" +
		"gGGGGGgggGGGGGGg" +
		"ggGGGggggggGGGgg" +
		"ggggGgggggggGggg" +
		"gGggGgGgggGgGgGg" +
		"gGGgGGGgggGGGgGg" +
		"ggGGGGggGgGGGGgg" +
		"GgGGGGgGGGgGGGgG" +
		"GGgGGgGGgGGGGgGG" +
		"gGGGGGGgggGGGGGg" +
		"ggGGGGggggggGGgg",
	field.Tree: "" +
		"gggggkkkkkkggggg" +
		"gggkkGGGGGGkkggg" +
		"ggkGGGgGGGGGGkgg" +
		"gkGGgggGGGGGGGkg" +
		"gkGGGgGGGGgGGGkg" +
		"kGGGGGGGGgggGGGk" +
		"kGGgGGGGGGgGGGGk" +
		"kGgggGGGGGGGGGGk" +
		"kGGgGGGGGGGGgGGk" +
		"gkGGGGGgGGGgggkg" +
		"gkkGGGgggGGGgkkg" +
		"ggkkkGGgGGGkkkgg" +
		"ggGGkkkttkkkGGgg" +
		"ggGGGGkttkGGGGgg" +
		"gggGGkttttkGGggg" +
		"gggggkkkkkkggggg",
	field.Water: "" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwWWWwwwwwwwwww" +
		"wwWwwwWwwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwWWWwww" +
		"wwwwwwwwwWwwwWww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwWWWwwwwwwwww" +
		"wwwWwwwWwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwwwwwww" +
		"wwwwwwwwwwwwWWww" +
		"wwwwwwwwwwwWwwWw",
	field.Roof: "" +
		"rrrrrrrRrrrrrrrR" +
		"rrrrrrrRrrrrrrrR" +
		"rrrrrrrRrrrrrrrR" +
		"RRRRRRRRRRRRRRRR" +
		"rrrRrrrrrrrRrrrr" +
		"rrrRrrrrrrrRrrrr" +
		"rrrRrrrrrrrRrrrr" +
		"RRRRRRRRRRRRRRRR" +
		"rrrrrrrRrrrrrrrR" +
		"rrrrrrrRrrrrrrrR" +
		"rrrrrrrRrrrrrrrR" +
		"RRRRRRRRRRRRRRRR" +
		"rrrRrrrrrrrRrrrr" +
		"rrrRrrrrrrrRrrrr" +
		"rrrRrrrrrrrRrrrr" +
		"RRRRRRRRRRRRRRRR",
	field.Wall: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"cccccccccccccccc" +
		"ccccttttttttcccc" +
		"cccctWWttWWtcccc" +
		"cccctWWttWWtcccc" +
		"ccccttttttttcccc" +
		"cccctWWttWWtcccc" +
		"cccctWWttWWtcccc" +
		"ccccttttttttcccc" +
		"cccccccccccccccc" +
		"cccccccccccccccc" +
		"cccccccccccccccc" +
		"PPPPPPPPPPPPPPPP" +
		"PPPPPPPPPPPPPPPP" +
		"kkkkkkkkkkkkkkkk",
	field.Door: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"ccckkkkkkkkkkkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"cccktttttttytkcc" +
		"cccktttttttytkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"cccktttttttttkcc" +
		"PPPktttttttttkPP" +
		"PPPktttttttttkPP" +
		"kkkkkkkkkkkkkkkk",
	field.RestSign: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"cckkkkkkkkkkkkcc" +
		"cckeeeeeeeeeekcc" +
		"cckevveeeevvekcc" +
		"cckvvvveevvvvkcc" +
		"cckvvvvvvvvvvkcc" +
		"cckevvvvvvvvekcc" +
		"cckeevvvvvveekcc" +
		"cckeeevvvveeekcc" +
		"cckeeeevveeeekcc" +
		"cckeeeeeeeeeekcc" +
		"cckkkkkkkkkkkkcc" +
		"PPPPPPPPPPPPPPPP" +
		"PPPPPPPPPPPPPPPP" +
		"kkkkkkkkkkkkkkkk",
	field.ShopSign: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"cckkkkkkkkkkkkcc" +
		"cckeeeeeeeeeekcc" +
		"cckeeekkkkeeekcc" +
		"cckeekyyyykeekcc" +
		"cckekyykkyykekcc" +
		"cckekyykyyykekcc" +
		"cckekyykkyykekcc" +
		"cckeekyyyykeekcc" +
		"cckeeekkkkeeekcc" +
		"cckeeeeeeeeeekcc" +
		"cckkkkkkkkkkkkcc" +
		"PPPPPPPPPPPPPPPP" +
		"PPPPPPPPPPPPPPPP" +
		"kkkkkkkkkkkkkkkk",
	field.StorageSign: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"cckkkkkkkkkkkkcc" +
		"cckeeeeeeeeeekcc" +
		"cckeebbeebbeekcc" +
		"cckbebbeebbebkcc" +
		"cckbbeeeeeebbkcc" +
		"cckbbebbbbebbkcc" +
		"cckeebbbbbbeekcc" +
		"cckebbbbbbbbekcc" +
		"cckeebbbbbbeekcc" +
		"cckeeeeeeeeeekcc" +
		"cckkkkkkkkkkkkcc" +
		"PPPPPPPPPPPPPPPP" +
		"PPPPPPPPPPPPPPPP" +
		"kkkkkkkkkkkkkkkk",
	field.FusionSign: "" +
		"kkkkkkkkkkkkkkkk" +
		"cccccccccccccccc" +
		"cckkkkkkkkkkkkcc" +
		"cckbbbbyybbbbkcc" +
		"cckbbbbyybbbbkcc" +
		"cckbbbyyyybbbkcc" +
		"cckyyyyyyyyyykcc" +
		"cckbyyyyyyyybkcc" +
		"cckbbyyyyyybbkcc" +
		"cckbbyyyyyybbkcc" +
		"cckbyyybbyyybkcc" +
		"cckbyybbbbyybkcc" +
		"cckkkkkkkkkkkkcc" +
		"PPPPPPPPPPPPPPPP" +
		"PPPPPPPPPPPPPPPP" +
		"kkkkkkkkkkkkkkkk",
	field.Villager: "" +
		"ggggkkkkkkkkgggg" +
		"gggkhhhhhhhhkggg" +
		"ggkhhhhhhhhhhkgg" +
		"ggkhhsssssshhkgg" +
		"ggkhsssssssshkgg" +
		"ggkhsksssskshkgg" +
		"ggkhsksssskshkgg" +
		"ggkhsssssssshkgg" +
		"gggkkssffsskkggg" +
		"ggggkkkkkkkkgggg" +
		"gggkooooooookggg" +
		"ggksooooooooskgg" +
		"ggkkooooooookkgg" +
		"gggkooooooookggg" +
		"gggkkttkkttkkggg" +
		"ggggkkkggkkkgggg",
	field.ForestFloor: "" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqQqqqqqqqqqqqq" +
		"qqqqQqQqqqqqqqqq" +
		"qqqqqQqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqttqqq" +
		"qqqqqqqqqqqqtqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqQqQqqqqqqqqqqq" +
		"qqqQqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq",
	field.Fern: "" +
		"qqqQqqqqqqqQqqqq" +
		"qQqQqQqqqQqQqQqq" +
		"qGQQQGqqqGQQQGqq" +
		"QqGQGqQqQqGQGqQq" +
		"GQQQQQGqGQQQQQGq" +
		"qGGQGGqqqGGQGGqq" +
		"QqGQGqQqQqGQGqQq" +
		"GQQQQQGQGQQQQQGQ" +
		"qGGQGGqQqGGQGGqQ" +
		"qQqQqQqQqQqQqQqQ" +
		"QGqQQGQQQGqQQGQQ" +
		"qQGQQqGQGqQGQQGq" +
		"GQQQQQQQQQQQQQQQ" +
		"qGGQGGqQqGGQGGqQ" +
		"qqqQqqQQQqqQqqQQ" +
		"qqqqqqqQqqqqqqqQ",
	field.Mushroom: "" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqkkkkqqqqqqqqq" +
		"qqkLlLLkqqqqQqqq" +
		"qkLLLLlLkqqqqQqq" +
		"qkkkkkkkkqqqqqqq" +
		"qqqkcckqqqqqqqqq" +
		"qqqkcckqqqqqqqqq" +
		"qqqqkkqqqqkkkqqq" +
		"qqqqqqqqqkLlLkqq" +
		"qqqqqqqqkLLLLLkq" +
		"qqqqqqqqkkkkkkkq" +
		"qqQqQqqqqqkckqqq" +
		"qqqQqqqqqqkkkqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq",
	field.Conifer: "" +
		"qqqqqqqkkqqqqqqq" +
		"qqqqqqkGQkqqqqqq" +
		"qqqqqkGGQQkqqqqq" +
		"qqqqkGGQQQQkqqqq" +
		"qqqkkGQQQQkkkqqq" +
		"qqqqkGGGQQQkqqqq" +
		"qqqkGGGQQQQQkqqq" +
		"qqkGGQGQQQQQQkqq" +
		"qqkkGGGQQQQkkkqq" +
		"qqqkGGQGQQQQkqqq" +
		"qqkGGGGQQQQQQkqq" +
		"qkGGQGGQGQQQQQkq" +
		"kGGGGGQGQQQQQQQk" +
		"kkkkkkkttkkkkkkk" +
		"qqQQqqkttkqqQQqq" +
		"qqqqqqkkkkqqqqqq",
	field.Stump: "" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqqqqqqqqqqqqq" +
		"qqqqkkkkkkkkqqqq" +
		"qqqkppppppppkqqq" +
		"qqkppPPPPPPppkqq" +
		"qqkpPppppppPpkqq" +
		"qqkpPpPPPPpPpkqq" +
		"qqkppPPPPPPppkqq" +
		"qqktppppppppdkqq" +
		"qqkttddddddddkqq" +
		"qqkttdtddtdddkqq" +
		"qkttddtddtdddtkq" +
		"qkkkttkkkkttkkkq" +
		"qqqQkkqQqqkkQqqq" +
		"qqqqqqqqqqqqqqqq",
	field.CaveMouth: "" +
		"NNNNNNNNNNNNNNNN" +
		"NNkkkkNNNkkkkkNN" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kkkkkkkkkkkkkkkk" +
		"kNNkkkNNNNkkkNNk" +
		"NNNNNNNNNNNNNNNN" +
		"AANNNAAAANNNAAAN" +
		"AAAAAAAAAAAAAAAA" +
		"PPAAAPPPPAAAAPPP",
	field.CaveFloor: "" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaAAaaaaaaaaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaaaaaaAaaaa" +
		"aaaaaaaaaaAAaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaAaaaaaaaaaaaaa" +
		"aaaAaaaaaaaaaaaa" +
		"aaaaaaaaaaaaAAaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaAAaaaaaaaa" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaaaaaaaaaaa",
	field.GlowMoss: "" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaqqqaaaaaaaa" +
		"aaaqqgqqqaaaaaaa" +
		"aaqqgyqqgqaaaaaa" +
		"aaqgqqqqqqqaaaaa" +
		"aaaqqqgyqqqaaaaa" +
		"aaaaqqqgqqaaaaaa" +
		"aaaaaqqqaaaaaaaa" +
		"aaaaaaaaaaaqqaaa" +
		"aaaaaaaaaqqgqqaa" +
		"aaAaaaaaaqgyqqqa" +
		"aaaAaaaaaqqqgqqa" +
		"aaaaaaaaaaqqqqaa" +
		"aaaaqqaaaaaaaaaa" +
		"aaaqgqqaaaaaaaaa" +
		"aaaaqqaaaaaaaaaa",
	field.CaveWall: "" +
		"nnnnnnnknnnnnnnn" +
		"nnnnnnNknnnnnnnn" +
		"nnnnnnNknnnnnnnN" +
		"nnnnnNNknnnnnnNN" +
		"NnnnNNkNknnnnNNk" +
		"kNNNNkNNNkkNNkkN" +
		"NkkkkNNNNNNkkNNN" +
		"nnnkNnnnnnnNkNnn" +
		"nnnNknnnnnnnNknn" +
		"nnnNknnnnnnnNknn" +
		"nnnNknnnnnnnNknn" +
		"nnNNknnnnnnNNknn" +
		"nNNkNknnnnNNkNkn" +
		"kkkNNNkkkkkkNNNk" +
		"NNNNNNNNNNNNNNNN" +
		"NNNNNNNNNNNNNNNN",
	field.Stalagmite: "" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaakkaaaaaaa" +
		"aaaaaakankaaaaaa" +
		"aaaaaakanNkaaaaa" +
		"aaaaaakanNkaaaaa" +
		"aaaaakannNkaaaaa" +
		"aaaaakannNkaaaaa" +
		"aaakakannNNkaaaa" +
		"aakakannnNNkaaaa" +
		"aakakannnNNkkaaa" +
		"akannkannNNkNkaa" +
		"akannkannNNNkNka" +
		"kannnkannnNNkNNk" +
		"kannNkannnNNkNNk" +
		"AkkkkkkkkkkkkkkA" +
		"AAAAAAAAAAAAAAAA",
	field.Crystal: "" +
		"aaaaaaaaaaaaaaaa" +
		"aaaaaaakkaaaaaaa" +
		"aaaaaakexkaaaaaa" +
		"aaaaakexxwkaaaaa" +
		"aakaakexxwkaaaaa" +
		"akxkakexxwkakkaa" +
		"kexwkkexxwkkxwka" +
		"kexwkkexxwkexwka" +
		"kexwkkexxwkexwka" +
		"kexxwkexxwkexwka" +
		"akexwkexxwkexwka" +
		"akexwkexxwkxwkaa" +
		"aakexkexxwkxwkaa" +
		"aAkkxkexxwkwkAaa" +
		"AAAkkkkkkkkkkAAA" +
		"aAAAAAAAAAAAAAAa",
	field.GrasslandRivalFigure: "" +
		"ggggggkkkkkggggg" +
		"ggggkkyyyyykkggg" +
		"gggkyyyyyyyyykgg" +
		"gggkyyyyyyyyyykg" +
		"ggkyyysyysyyykgg" +
		"ggkyyssssssyykgg" +
		"ggkysskssksssykg" +
		"gggksskssksskkgg" +
		"gggkssssssssgkgg" +
		"ggggkWWWWWWkgggg" +
		"gggkWwWWWWwWkkkg" +
		"ggkskcccccckWWWk" +
		"ggkkkcccccckkWWk" +
		"ggggkcccccckgkkg" +
		"ggggkbbkkbbkgggg" +
		"ggggkkkggkkkgggg",
	field.ForestRivalFigure: "" +
		"qqqqqqqkkqqqqqqq" +
		"qqqqqkkgGkkqqqqq" +
		"qqqqkGgGGGgkqqqq" +
		"qqqkGGgGGGGGkqqq" +
		"qqqkGkkkkkkGkqqq" +
		"qqkGkhsssshkGkqq" +
		"qqkGksssssskGkqq" +
		"qqkGkskssksskGkq" +
		"qqqkkskssksskkqq" +
		"qqqqkssssssskqqq" +
		"qqqkGkkkkkkGkqqq" +
		"qqkGGGgyygGGGkqq" +
		"qqkskGGggGGkskqq" +
		"qqqkkGGGGGGkkqqq" +
		"qqqqkttkkttkqqqq" +
		"qqqqkkkqqkkkqqqq",
	field.CaveRivalFigure: "" +
		"aaaaakkkkkkaaaaa" +
		"aaakkLLLLLLkkaaa" +
		"aakLLLlLLLLLLkaa" +
		"aakLkkkkkkkkLkaa" +
		"aakLkxekkxekLkaa" +
		"aakLkxxkkxxkLkaa" +
		"aakLLkkkkkkLLkaa" +
		"aakLssksskssLkaa" +
		"aakLssssssssLkaa" +
		"aaakLssssssLkaaa" +
		"aaakNkkkkkkNkaaa" +
		"aakNNNNxxNNNNkaa" +
		"aakskNNxxNNkskaa" +
		"aaakkNNNNNNkkaaa" +
		"aaaakttkkttkaaaa" +
		"aaaakkkaakkkaaaa",
	field.HallFloor: "" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"PPPPPPPPPPPPPPPP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"cccccccPcccccccP" +
		"PPPPPPPPPPPPPPPP",
	field.Carpet: "" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrRrrrrrrrrrrrr" +
		"rrRyRrrrrrrrrrrr" +
		"rrrRrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrRrrrr" +
		"rrrrrrrrrrRyRrrr" +
		"rrrrrrrrrrrRrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr" +
		"rrrrrrrrrrrrrrrr",
	field.HallWall: "" +
		"NNNNNNNNNNNNNNNN" +
		"llllllllllllllll" +
		"LLLLLLLLLLLLLLLL" +
		"NNNNNNNNNNNNNNNN" +
		"nnnnnnnNnnnnnnnn" +
		"nnnnnnnNnnnnnnnn" +
		"nnnnnnnNnnnnnnnn" +
		"NNNNNNNNNNNNNNNN" +
		"nnnNnnnnnnnnNnnn" +
		"nnnNnnnnnnnnNnnn" +
		"nnnNnnnnnnnnNnnn" +
		"NNNNNNNNNNNNNNNN" +
		"nnnnnnnNnnnnnnnn" +
		"nnnnnnnNnnnnnnnn" +
		"nnnnnnnNnnnnnnnn" +
		"NNNNNNNNNNNNNNNN",
	field.Pillar: "" +
		"ccckkkkkkkkkkccP" +
		"cckyyyyyyyyyykcP" +
		"cckkkkkkkkkkkkcP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"PPPPkeecccPkPPPP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"cccckeecccPkcccP" +
		"cckkkkkkkkkkkkcP" +
		"cckyyyyyyyyyykcP" +
		"ckyyyyyyyyyyyykP" +
		"PkkkkkkkkkkkkkkP",
	field.ChampionFigure: "" +
		"rrrrkrrkkrrkrrrr" +
		"rrrkykkyykkykrrr" +
		"rrrkyyyxxyyykrrr" +
		"rrRkkkkkkkkkkrrr" +
		"rrkhhhhhhhhhhkrr" +
		"rrkhhsssssshhkrr" +
		"rrkhsskssksshkrr" +
		"rrkhsskssksshkrr" +
		"rrkhsssssssshkrr" +
		"rrrkhsssssshkrrr" +
		"rrkLkkkkkkkkLkrr" +
		"rkLLeeeyyeeeLLkr" +
		"rkLskeeeeeeksLkr" +
		"rkLLkeeeeeekLLkr" +
		"rkLLkttkkttkLLkr" +
		"rkkkkkkkkkkkkkkr",
}

const (
	heroDown = "" +
		"................" +
		".....kkkkkk....." +
		"....kyyyyyyk...." +
		"...kyyyyyyyyk..." +
		"...kyyyyyyyyk..." +
		".kkkkkkkkkkkkkk." +
		"...khsssssshk..." +
		"...kskssssksk..." +
		"...kskssssksk..." +
		"....kssssssk...." +
		"...kuuuuuuuuk..." +
		"..kskuuuuuuksk.." +
		"..kkkuuuuuukkk.." +
		"....kuukkuuk...." +
		"....kttkkttk...." +
		".....kk..kk....."
	heroUp = "" +
		"................" +
		".....kkkkkk....." +
		"....kyyyyyyk...." +
		"...kyyyyyyyyk..." +
		"...kyyyyyyyyk..." +
		".kkkkkkkkkkkkkk." +
		"...khhhhhhhhk..." +
		"...khhhhhhhhk..." +
		"...khhhhhhhhk..." +
		"....khhhhhhk...." +
		"...kuuuuuuuuk..." +
		"..kskuuuuuuksk.." +
		"..kkkuuuuuukkk.." +
		"....kuukkuuk...." +
		"....kttkkttk...." +
		".....kk..kk....."
	heroRight = "" +
		"................" +
		".....kkkkkk....." +
		"....kyyyyyyk...." +
		"...kyyyyyyyyk..." +
		"...kyyyyyyyyk..." +
		"..kkkkkkkkkkkkk." +
		"....khhhsssk...." +
		"....khhhsksk...." +
		"....khhsskskk..." +
		".....ksssssk...." +
		"....kuuuuuuk...." +
		"....kuuksuuk...." +
		"....kuuksuuk...." +
		"....kuukkuuk...." +
		"....kttkktttk..." +
		".....kk..kkk...."
)
