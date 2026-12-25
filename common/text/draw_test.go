package text

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/ryomak/gameboys/common/canvas"
)

func sorted(s string) []rune {
	runes := []rune(s)
	slices.Sort(runes)
	return runes
}

const (
	paper = 9
	ink   = 5
)

func newPaper() *canvas.Canvas {
	c := canvas.New()
	c.Clear(paper)
	return c
}

// inked は、色が ink の画素を左上から順に返す。
func inked(c *canvas.Canvas) []image.Point {
	var points []image.Point
	for i, color := range c.Pix {
		if color == ink {
			points = append(points, image.Pt(i%canvas.Width, i/canvas.Width))
		}
	}
	return points
}

func TestDrawPlacesGlyphPixels(t *testing.T) {
	var a, b [GlyphHeight]uint16
	a[0], a[12] = 0x8010, 0x0010 // 左上、右上、右下
	b[1] = 0x8400                // 半角の両端
	font := &Font{Glyphs: string(AppendGlyph(AppendGlyph(nil, '1', 6, b), 'あ', 12, a))}

	c := newPaper()
	font.Draw(c, "あ1\n1", 20, 30, ink)
	want := []image.Point{{20, 30}, {31, 30}, {32, 31}, {37, 31}, {31, 42}, {20, 31 + LineHeight}, {25, 31 + LineHeight}}
	if got := inked(c); !slices.Equal(got, want) {
		t.Fatalf("drawn pixels = %v, want %v", got, want)
	}
}

func TestDrawClipsAtScreenEdge(t *testing.T) {
	c := newPaper()
	testFont.Draw(c, "あい", canvas.Width-12, canvas.Height-1, ink)
	testFont.Draw(c, "あい", -12, -1, ink)
	if got, want := inked(c), []image.Point{{canvas.Width - 12, canvas.Height - 1}}; !slices.Equal(got, want) {
		t.Fatalf("drawn pixels = %v, want %v", got, want)
	}
}

func TestMissingCharacterIsVisible(t *testing.T) {
	if testFont.Has('龍') {
		t.Fatal("Has() = true for a character not in the font")
	}
	c := newPaper()
	testFont.Draw(c, "龍", 0, 0, ink)
	if len(inked(c)) == 0 {
		t.Fatal("nothing drawn for a missing character")
	}
}

func TestBoxKeepsTextInsideTheFrame(t *testing.T) {
	solid := [GlyphHeight]uint16{}
	for i := range solid {
		solid[i] = 0xFFF0
	}
	font := &Font{Glyphs: string(AppendGlyph(nil, 'あ', 12, solid))}
	const border, fill = 1, 2

	for _, box := range []Box{
		{X: 8, Y: 100, Width: 224, Height: 52, Border: border, Fill: fill, Ink: ink},
		{X: 3, Y: 5, Width: 51, Height: 37, Border: border, Fill: fill, Ink: ink},
	} {
		s := strings.Repeat("あ", 100)
		pages := box.Pages(font, s)
		var joined string
		for _, page := range pages {
			joined += strings.Join(page, "")
			c := newPaper()
			box.Draw(c, font, page)
			inner := image.Rect(box.X+1, box.Y+1, box.X+box.Width-1, box.Y+box.Height-1)
			outer := inner.Inset(-1)
			count := 0
			for i, color := range c.Pix {
				p := image.Pt(i%canvas.Width, i/canvas.Width)
				switch {
				case !p.In(outer):
					if color != paper {
						t.Fatalf("%v outside the box = %d", p, color)
					}
				case !p.In(inner):
					if color != border {
						t.Fatalf("%v on the border = %d", p, color)
					}
				case color == ink:
					count++
				case color != fill:
					t.Fatalf("%v inside the box = %d", p, color)
				}
			}
			if want := len([]rune(strings.Join(page, ""))) * 12 * GlyphHeight; count != want {
				t.Fatalf("%d pixels of text drawn, want %d", count, want)
			}
		}
		if joined != s || len(pages) < 2 {
			t.Fatalf("%d pages hold %q, want all of the text over several pages", len(pages), joined)
		}
	}
}
