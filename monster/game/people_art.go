package game

import (
	"github.com/ryomak/gameboys/common/canvas"
	"github.com/ryomak/gameboys/monster/field"
)

func person(dots string) drawing {
	return drawing{width: 16, height: 32, dots: dots, colors: &symbolColors{
		'k': colorOutline, 'h': colorHair, 'H': colorTrunk, 't': colorCreamDark,
		's': colorSkin, 'S': colorCreamLight, 'p': colorPinkMid,
		'y': colorYellowMid, 'Y': colorYellowLight, 'a': colorYellowDark, 'w': colorCreamShine,
		'r': colorRedDark, 'R': colorRedMid, 'o': colorRedLight,
		'b': colorBlueDark, 'B': colorBlueMid, 'L': colorBlueLight,
		'd': colorStoneDark, 'D': colorStoneMid,
	}}
}

func (art *fieldArt) initHero() {
	const front = hat + face + jacket
	const rear = hat + back + pack
	art.endingHero = endingHeroDrawing().image()
	art.hero[field.Down] = person(front + boots).image()
	art.hero[field.Up] = person(rear + boots).image()
	art.hero[field.Right] = person(profile + sideJacket + sideBoots).image()
	art.hero[field.Left] = mirrored(art.hero[field.Right])
	art.steps[field.Down] = [2]canvas.Image{
		person(front + stride).image(),
		person(front + otherStride).image(),
	}
	art.steps[field.Up] = [2]canvas.Image{
		person(rear + stride).image(),
		person(rear + otherStride).image(),
	}
	art.steps[field.Right] = [2]canvas.Image{
		person(profile + armBack + sideForward).image(),
		person(profile + armForward + sideBack).image(),
	}
	for i, img := range art.steps[field.Right] {
		art.steps[field.Left][i] = mirrored(img)
	}
}

func mirrored(img canvas.Image) canvas.Image {
	img.Pix = append([]uint8(nil), img.Pix...)
	mirror(img)
	return img
}

const hat = "" +
	".....kkkkkk....." +
	"....kYYYYyyk...." +
	"...kYwwYYyyak..." +
	"...kYYYYyyyak..." +
	"...kRRRRrrrrk..." +
	".kkYYYYyyyyyakk." +
	"kYYYYyyyyyyyyyak" +
	".kkkkkkkkkkkkkk."

const face = "" +
	"..kHhhhtthhhhk.." +
	"..khhtsssshthk.." +
	"..khtskssksthk.." +
	"..ktsSkssksstk.." +
	"..ktsSsssssstk.." +
	"...khpssssphk..." +
	"....ktsssstk...." +
	".....kkttkk....."

const back = "" +
	"..khHHHhhHHhhk.." +
	"..kHHHhhHHhhhk.." +
	"..kHhhhHhhhhhk.." +
	"..khhHhhhhhhhk.." +
	"..khhhhhhhhhhk.." +
	"...khhkhhkhhk..." +
	"....kkhkhhkk...." +
	".....kkkkkk....."

const profile = "" +
	".....kkkkkk....." +
	"....kYYYYyyk...." +
	"...kYwwYYyyak..." +
	"...kYYYYyyyak..." +
	"...kRRRRrrrrkk.." +
	"..kYYYYyyyyyyyk." +
	"..kyyyyyaaaayyyk" +
	"..kkkkkkkkkkkkk." +
	"..kHHHhhhtttk..." +
	"..kHHhhhtsssk..." +
	"..kHhhthsskSk..." +
	"..khhtshsskskk.." +
	"..khhhtssssssk.." +
	"...khhhsspssk..." +
	"....khhttssk...." +
	".....kkkkkk....."

const jacket = "" +
	"....krRRRRrk...." +
	"...kLLkrrkBBk..." +
	"..kLLBkwwkBBbk.." +
	"..kLBkBwwBBkbk.." +
	"..kBBkBwwBBkbk.." +
	"..kbbkBwwBBkbk.." +
	"..ksskbbbbbktk.." +
	"...kkkDDdddkk..."

const pack = "" +
	"....krRRRRrk...." +
	"...kLkkkkkkBk..." +
	"..kLkoooRRRkbk.." +
	"..kBkRRyyRrkbk.." +
	"..kBkrrrrrrkbk.." +
	"..kbkoRRRRrkbk.." +
	"..ksskrrrrkttk.." +
	"...kkkDDdddkk..."

const boots = "" +
	"....kDDddddk...." +
	"....kDDkkddk...." +
	"....kDdkkddk...." +
	"....kddkkddk...." +
	"....kwwkkwwk...." +
	"...kRRrkkRRrk..." +
	"...krrrkkrrrk..." +
	"...kkkk..kkkk..."

const stride = "" +
	"....kDDddddk...." +
	"....kDDkkddk...." +
	"....kDdkkwwk...." +
	"....kDdkkRrrk..." +
	"....kwwkkrrrk..." +
	"...kRRRrkkkk...." +
	"...krrrrk......." +
	"...kkkkkk......."

const otherStride = "" +
	"....kDDddddk...." +
	"....kDDkkddk...." +
	"....kwwkkddk...." +
	"...kRRrkkddk...." +
	"...krrrkkwwk...." +
	"....kkkkRRRrk..." +
	".......krrrrk..." +
	".......kkkkkk..."

const armBack = "" +
	"....krrRRRrk...." +
	"...krkLLLBkBk..." +
	"..kokLLBBkBbkk.." +
	"..kRkLBBbkBksk.." +
	"..kkBBbbkBbkk..." +
	"..kSsstkbbbk...." +
	"...kkkkBBbbk...." +
	"....kkDDdddk...."

const armForward = "" +
	"....krrRRRrk...." +
	"...krkLLLBkBk..." +
	"..koRkLLBBkbk..." +
	"..kRRrkLBBkbk..." +
	"..krrrkBBbbkk..." +
	"..kRRRkbbbSstk.." +
	"...krrBkkkttk..." +
	"....kkDDdddk...."

const sideJacket = "" +
	"....krrRRRrk...." +
	"...krkLLLBkBk..." +
	"..koRkLLBBkbk..." +
	"..kRRkLBBbkbk..." +
	"..krrkBBbbkbk..." +
	"..kRRkbbbbkbk..." +
	"...krkSsstkbk..." +
	"....kkkkkkdk...."

const sideBoots = "" +
	".....kDDdddk...." +
	".....kDDdddk...." +
	".....kDdddk....." +
	".....kDdddk....." +
	".....kwwwtk....." +
	".....kRRRrrk...." +
	".....krrrrrrk..." +
	".....kkkkkkkk..."

const sideForward = "" +
	"....kDDdddk....." +
	"....kddDDddk...." +
	"...kddkkDDddk..." +
	"..kddk..kDDdk..." +
	".kwwk....kwwk..." +
	".krrk....kRRRrk." +
	"..krrk...krrrrrk" +
	"...kkk...kkkkkkk"

const sideBack = "" +
	"....kDDdddk....." +
	"...kDDdddddk...." +
	"..kDDdkkdddk...." +
	".kDDdk..kdddk..." +
	"kRwwk....kttk..." +
	"kRRk.....krrrk.." +
	".kRrk....krrrrk." +
	"..kkk....kkkkkk."

// 仲間の絵とメッセージ枠の間は20画素しかないため、ここでは小さい立ち絵を使う。
func endingHeroDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			's': colorSkin,
			'h': colorHair,
			'u': colorShirt,
			'y': colorHat,
			'k': colorOutline,
		},
		dots: "" +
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
			".....kk..kk.....",
	}
}

func villagerDrawing() drawing {
	return person("" +
		".....kkkkkk....." +
		"...kkHHHHhhkk..." +
		"..kHHttHHHhhhk.." +
		".kHHtHHHhhHHhhk." +
		".kHHHHHhhhhhhhk." +
		".kHHHhhhtthhhhk." +
		".kHhhhttsssthhk." +
		".khhhtssSSssthk." +
		".khhtsSsssssshk." +
		".khhssksskssthk." +
		".khhsSksskssthk." +
		".khhspsssspsthk." +
		".khhtssrrssthhk." +
		".khhhtssssthhhk." +
		"..khhhkttkhhhk.." +
		"...kkkwwwwkkk..." +
		"...kooRwwRRrk..." +
		"..koooRyyRRrrk.." +
		"..koRkRyyRRkrk.." +
		"..kRRkRRRRRkrk.." +
		"..krrkyyyyykrk.." +
		"..kwwkRRRRrkwk.." +
		"..kstkRRRRrktk.." +
		"...kkRoRRRrkk..." +
		"...koRoRRRrrk..." +
		"...koRoRRRrrk..." +
		"..koRRRRRRrrrk.." +
		"..kwwwwwwwwwtk.." +
		"...kkkkkkkkkk..." +
		"....kttkkttk...." +
		"...khhhkkhhhk..." +
		"...kkkk..kkkk...")
}

func grasslandRivalFigureDrawing() drawing {
	return person(
		".....kkkkkk....." +
			"...kkYYYYyykk..." +
			"..kYYwwYYYyyyk.." +
			".kYYYYYYyyyaayk." +
			".kYYyyYYayyyyak." +
			".kyyayyyaayyyak." +
			".kyayyyaayyyaak." +
			".kaayaattaayyak." +
			".kayahhtthhayak." +
			".kaaytsssshtyak." +
			".kayatksskstyak." +
			"..katSkssksstk.." +
			"..ktsSsssssstk.." +
			"...kapsssspak..." +
			"....ktsssstk...." +
			".....kkttkk....." +
			"....kbLLLLbk...." +
			"...kwwBBBBwwkk.." +
			"..kwSSkbbkSSSk.." +
			"..kwSkSwwSSktk.." +
			"..kSSkSwwSSktk.." +
			"..kttkSSSSSktk.." +
			"..kssktttttktk.." +
			"...kkkBBbbbkk..." + boots)
}

func forestRivalFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'g': colorGrass,
			'G': colorTuft,
			't': colorTrunk,
			's': colorSkin,
			'h': colorHair,
			'y': colorHat,
			'k': colorOutline,
			'q': colorMoss,
		},
		dots: "" +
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
	}
}

func caveRivalFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			's': colorSkin,
			'k': colorOutline,
			'e': colorEye,
			'l': colorLilac,
			'L': colorViolet,
			'a': colorCaveFloor,
			'N': colorDeepRock,
			'x': colorCrystal,
		},
		dots: "" +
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
	}
}

func championFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			't': colorTrunk,
			'r': colorRoof,
			'R': colorRoofLine,
			's': colorSkin,
			'h': colorHair,
			'y': colorHat,
			'k': colorOutline,
			'e': colorEye,
			'L': colorViolet,
			'x': colorCrystal,
		},
		dots: "" +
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
}

func yomiFigureDrawing() drawing {
	return drawing{
		width: 16, height: 16,
		colors: &symbolColors{
			'a': colorStoneDark,
			'k': colorOutline,
			'w': colorStoneShine,
			's': colorSkin,
			'b': colorViolet,
			'x': colorCrystal,
			'y': colorHat,
		},
		dots: "" +
			"aaaaakkkkkkaaaaa" +
			"aaakkwwwwwwkkaaa" +
			"aakwwwwwwwwwwkaa" +
			"aakwwwkwwwwwwkaa" +
			"akwwwsskkwwwwwka" +
			"akwwsssssskkwwka" +
			"akwwsksssskswwka" +
			"akwwsksssskswwka" +
			"akwsssssssssswka" +
			"aakwsssssssswkaa" +
			"aakbkksssskkbkaa" +
			"akbbbbyxxybbbbka" +
			"akbsbbbyybbbsbka" +
			"akkbbbbbbbbbbkka" +
			"aakbbbbbbbbbbkaa" +
			"aakkkkkkkkkkkkaa",
	}
}
