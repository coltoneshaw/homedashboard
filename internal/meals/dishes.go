package meals

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"sync"
)

// A drawn dish is a plate seen from above on a table, in colors that follow
// from the dinner's place in the list. The stand-in Mealie serves it as a
// recipe's picture and the seed keeps it, so a wall on sample dinners shows
// pictures. Nothing here is a photograph of anything.
const (
	dishW = 480
	dishH = 320
)

// dishless is the sample dinner that has no picture, so the wall also shows a
// recipe without one.
const dishless = 5

// SampleImageToken is the token Mealie names the n-th sample dinner's picture
// by, "" for the one with none.
func SampleImageToken(n int) string {
	if n == dishless || n < 0 || n >= len(dinners) {
		return ""
	}
	return fmt.Sprintf("dish%d", n)
}

// SampleImage draws the n-th sample dinner's picture as a JPEG of a few
// kilobytes. It is the same bytes every time.
func SampleImage(n int, full bool) ([]byte, error) {
	key := [2]int{n, 0}
	if full {
		key[1] = 1
	}
	drawnMu.Lock()
	defer drawnMu.Unlock()
	if raw, ok := drawn[key]; ok {
		return raw, nil
	}
	raw, err := drawDish(n, full)
	if err != nil {
		return nil, err
	}
	drawn[key] = raw
	return raw, nil
}

// drawn keeps what was drawn: a picture is the same every time and a pixel
// loop is slow under the race detector, which every stand-in would pay for.
var (
	drawnMu sync.Mutex
	drawn   = map[[2]int][]byte{}
)

func drawDish(n int, full bool) ([]byte, error) {
	w, h := dishW, dishH
	if full {
		w, h = dishW*3/2, dishH*3/2
	}
	scale := float64(w) / dishW
	hue := math.Mod(float64(n)*0.17+0.05, 1)
	table, shade := hsv(hue, 0.35, 0.55), hsv(hue, 0.4, 0.3)
	plate := color.RGBA{R: 244, G: 241, B: 236, A: 255}
	rim := mixRGBA(plate, table, 0.25)
	edge := mixRGBA(table, color.RGBA{A: 255}, 0.35)
	food := hsv(math.Mod(hue+0.45, 1), 0.65, 0.85)
	green := color.RGBA{R: 84, G: 140, B: 70, A: 255}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)/2
	r118, r128, r150, r158 := 118*scale, 128*scale, 150*scale, 158*scale
	for y := range h {
		row := mixRGBA(table, shade, float64(y)/float64(h))
		dy := float64(y) - cy
		for x := range w {
			dx := float64(x) - cx
			d2 := dx*dx + dy*dy
			c := row
			switch {
			case d2 < r118*r118:
				c = food
				// A few dabs of green around the food.
				if d := math.Sqrt(d2) / scale; d > 30 && math.Mod(d, 28) < 9 && math.Sin((math.Atan2(dy, dx)*3+float64(n))*2) > 0.8 {
					c = green
				}
			case d2 < r128*r128:
				c = rim
			case d2 < r150*r150:
				c = plate
			case d2 < r158*r158:
				c = edge
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 70}); err != nil {
		return nil, fmt.Errorf("meals: draw dish %d: %w", n, err)
	}
	return out.Bytes(), nil
}

func mixRGBA(a, b color.RGBA, t float64) color.RGBA {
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
