package movies

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strings"
	"sync"
)

// A drawn poster is a card in a film's own color with its initials on it. The
// stand-in Seerr answers with it for every sample film and a seed stores it,
// so a screen on made-up films still shows posters. Nothing here is taken from
// anyone's artwork.
const (
	drawnW = 300
	drawnH = 450
)

// glyphs are the letters in a 5 by 7 grid, one string a row, # for ink.
var glyphs = map[rune][7]string{
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".###.", "#...#", "#....", "#....", "#....", "#...#", ".###."},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'G': {".###.", "#...#", "#....", "#.###", "#...#", "#...#", ".###."},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'I': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "#####"},
	'J': {"..###", "...#.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'O': {".###.", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'P': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'Q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	'S': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'Z': {"#####", "....#", "...#.", "..#..", ".#...", "#....", "#####"},
}

// initials are the first letters of the first three words of a title that
// are letters, in capitals.
func initials(title string) []rune {
	var out []rune
	for w := range strings.FieldsSeq(title) {
		for _, r := range strings.ToUpper(w) {
			if _, ok := glyphs[r]; ok {
				out = append(out, r)
				break
			}
		}
		if len(out) == 3 {
			break
		}
	}
	return out
}

// drawnCache keeps each card drawn once in the process. A card follows only
// from its id and title, and the stand-in Seerr of every test asks again for
// the same few films, so drawing them each time made the tests crawl.
var drawnCache sync.Map

type drawnKey struct {
	id    int64
	title string
}

// DrawPoster draws the card for a film: a color that follows from its id, a
// soft light across it, a plain shape and the title's initials. It is a JPEG
// of a few kilobytes. The bytes are shared: a caller must not change them.
func DrawPoster(id int64, title string) ([]byte, error) {
	key := drawnKey{id, title}
	if b, ok := drawnCache.Load(key); ok {
		return b.([]byte), nil //nolint:forcetypeassert // only []byte is stored
	}
	b, err := drawPoster(id, title)
	if err != nil {
		return nil, err
	}
	drawnCache.Store(key, b)
	return b, nil
}

func drawPoster(id int64, title string) ([]byte, error) {
	hue := float64(id*47%360) / 360
	top, bottom := hsv(hue, 0.5, 0.75), hsv(math.Mod(hue+0.06, 1), 0.6, 0.32)
	light := hsv(math.Mod(hue+0.1, 1), 0.3, 0.95)
	img := image.NewRGBA(image.Rect(0, 0, drawnW, drawnH))
	cx, cy := drawnW/2, drawnH*2/5
	for y := range drawnH {
		base := mix(top, bottom, float64(y)/drawnH)
		lit := mix(base, light, 0.55)
		row := img.Pix[y*img.Stride : y*img.Stride+drawnW*4]
		for x := range drawnW {
			c := base
			if dx, dy := x-cx, y-cy; dx*dx+dy*dy < 80*80 {
				c = lit
			}
			row[x*4], row[x*4+1], row[x*4+2], row[x*4+3] = c.R, c.G, c.B, c.A
		}
	}
	const scale = 8
	letters := initials(title)
	width := len(letters)*6*scale - scale
	x0, y0 := (drawnW-width)/2, drawnH*4/5-7*scale/2
	white := color.RGBA{R: 250, G: 250, B: 250, A: 255}
	for i, r := range letters {
		for row, line := range glyphs[r] {
			for col, ch := range line {
				if ch != '#' {
					continue
				}
				for dy := range scale {
					for dx := range scale {
						img.Set(x0+i*6*scale+col*scale+dx, y0+row*scale+dy, white)
					}
				}
			}
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 75}); err != nil {
		return nil, fmt.Errorf("movies: draw poster %d: %w", id, err)
	}
	return out.Bytes(), nil
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: 255}
}

// hsv is a color from hue, saturation and value, each 0 to 1.
func hsv(h, s, v float64) color.RGBA {
	i := int(h * 6)
	f := h*6 - float64(i)
	p, q, t := v*(1-s), v*(1-f*s), v*(1-(1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return color.RGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: 255}
}
