package idle

import (
	"image"
	"image/color"
	"strings"
)

// glyphs is a 5 by 7 letter shape for each character a label uses, one row
// per string. The labels are "SAMPLE 07 WIDE" and the like, so the font is
// only what they need.
var glyphs = map[rune][7]string{
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'I': {"01110", "00100", "00100", "00100", "00100", "00100", "01110"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'W': {"10001", "10001", "10001", "10101", "10101", "11011", "10001"},
}

// label writes text small in white on a dark pill in the top left corner,
// where the wall draws nothing over a photo. Its size follows the picture's.
func label(img *image.RGBA, text string) {
	b := img.Bounds()
	unit := max(2, min(b.Dx(), b.Dy())/90)
	text = strings.ToUpper(text)
	pad := unit * 3
	left, top := unit*5, unit*5
	width := pad*2 + len([]rune(text))*6*unit - unit
	height := pad*2 + 7*unit
	fill := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := max(y0, b.Min.Y); y < min(y1, b.Max.Y); y++ {
			for x := max(x0, b.Min.X); x < min(x1, b.Max.X); x++ {
				img.SetRGBA(x, y, mix(img.RGBAAt(x, y), c, float64(c.A)/255))
			}
		}
	}
	fill(left, top, left+width, top+height, color.RGBA{A: 140})
	x := left + pad
	for _, r := range text {
		for row, bits := range glyphs[r] {
			for col, bit := range bits {
				if bit == '1' {
					fill(x+col*unit, top+pad+row*unit, x+(col+1)*unit, top+pad+(row+1)*unit, color.RGBA{R: 255, G: 255, B: 255, A: 255})
				}
			}
		}
		x += 6 * unit
	}
}
