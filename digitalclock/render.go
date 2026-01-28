package main

import (
	"image"
	"image/color"
	"strings"
)

type glyph struct {
	lines []string
	w     int
	h     int
}

func newGlyph(bitmap string) glyph {
	raw := strings.Split(bitmap, "\n")
	if len(raw) > 0 && raw[len(raw)-1] == "" {
		raw = raw[:len(raw)-1]
	}
	h := len(raw)

	w := 0
	if h > 0 {
		w = len(raw[0])
	}
	return glyph{lines: raw, w: w, h: h}
}

var glyphs = map[rune]glyph{
	'0': newGlyph(Zero),
	'1': newGlyph(One),
	'2': newGlyph(Two),
	'3': newGlyph(Three),
	'4': newGlyph(Four),
	'5': newGlyph(Five),
	'6': newGlyph(Six),
	'7': newGlyph(Seven),
	'8': newGlyph(Eight),
	'9': newGlyph(Nine),
	':': newGlyph(Colon),
}

func render(p reqParams) *image.RGBA {
	h := glyphs['0'].h
	totalW := 0
	for _, r := range p.timeStr {
		g := glyphs[r]
		totalW += g.w
	}

	imgW := totalW * p.scale
	imgH := h * p.scale
	img := image.NewRGBA(image.Rect(0, 0, imgW, imgH))
	paintBackground(img, color.RGBA{255, 255, 255, 255})

	xCursor := 0
	for _, r := range p.timeStr {
		g := glyphs[r]
		blitGlyph(img, g, xCursor, p.scale)
		xCursor += g.w
	}

	return img
}

func paintBackground(img *image.RGBA, c color.Color) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.Set(x, y, c)
		}
	}
}

func blitGlyph(img *image.RGBA, g glyph, xOffset, scale int) {
	for y := 0; y < g.h; y++ {
		row := g.lines[y]
		for x := 0; x < g.w; x++ {
			switch row[x] {
			case '1':
				paintBlock(img, (xOffset+x)*scale, y*scale, scale, Cyan)
			case '.':
			default:
			}
		}
	}
}

func paintBlock(img *image.RGBA, x, y, k int, col color.Color) {
	for dy := 0; dy < k; dy++ {
		for dx := 0; dx < k; dx++ {
			img.Set(x+dx, y+dy, col)
		}
	}
}
