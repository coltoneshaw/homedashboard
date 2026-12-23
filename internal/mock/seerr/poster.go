package seerr

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"strconv"
)

func itoa(n int) string { return strconv.Itoa(n) }

const (
	posterW = 300
	posterH = 450
)

// poster draws the picture for a film: a tone and a plain shape that both
// follow from the id. No text and nothing taken from any real artwork.
func poster(id int) ([]byte, error) {
	hue := float64((id*47)%360) / 360
	bg := hsv(hue, 0.45, 0.55)
	fg := hsv(math.Mod(hue+0.08, 1), 0.35, 0.92)
	img := image.NewRGBA(image.Rect(0, 0, posterW, posterH))
	shape := id % 3
	for y := range posterH {
		for x := range posterW {
			c := bg
			if inShape(shape, x, y) {
				c = fg
			}
			img.Set(x, y, c)
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 70}); err != nil {
		return nil, fmt.Errorf("seerr: draw poster %d: %w", id, err)
	}
	return out.Bytes(), nil
}

// inShape says whether a pixel is inside the shape: a disc, a band or a
// triangle, all in the middle third of the picture.
func inShape(shape, x, y int) bool {
	cx, cy := posterW/2, posterH*2/5
	switch shape {
	case 0:
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy < 90*90
	case 1:
		return y > cy-50 && y < cy+50
	default:
		// Apex at the top, widening down.
		top, bottom := cy-90, cy+90
		if y < top || y > bottom {
			return false
		}
		half := (y - top) * 100 / (bottom - top)
		return x > cx-half && x < cx+half
	}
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
