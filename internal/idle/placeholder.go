package idle

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"slices"
	"sync"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// PlaceholderAlbum is the id of the generated album, which a parent can hide
// like any other.
const PlaceholderAlbum = "placeholder"

// placeholderCount is how many pictures the sample set has: more than the
// wall's eight slots, so rotation has something to rotate.
const placeholderCount = 24

// shapeCycle is the order shapes come in: over eight pictures, three wide,
// three square and two tall, so the set is 9, 9 and 6.
var shapeCycle = [8]Shape{Wide, Square, Tall, Square, Wide, Tall, Square, Wide}

// originals are the dimensions each shape is generated as.
var originals = map[Shape][2]int{Wide: {2400, 1500}, Tall: {1500, 2400}, Square: {1800, 1800}}

// scene is one picture's colors: sky from top to bottom, the sun, two ranges
// of hills and the trees on the nearer one.
type scene struct {
	top, bottom, sun, far, near, trees color.RGBA
}

func rgb(hex uint32) color.RGBA {
	return color.RGBA{R: uint8(hex >> 16 & 0xff), G: uint8(hex >> 8 & 0xff), B: uint8(hex & 0xff), A: 255}
}

var scenes = [...]scene{
	{rgb(0xffd9a0), rgb(0xffb98a), rgb(0xfff1c4), rgb(0x6f5a9c), rgb(0x40407a), rgb(0x40407a)},
	{rgb(0xbfe6ff), rgb(0x9bd0f5), rgb(0xffffff), rgb(0x4a9d7a), rgb(0x2f725a), rgb(0x2f725a)},
	{rgb(0x2d3a6a), rgb(0x4a4a82), rgb(0xfff1c4), rgb(0xc06a87), rgb(0xf6ae93), rgb(0xf0a08a)},
	{rgb(0xfdd8e6), rgb(0xf9c3da), rgb(0xfff3d2), rgb(0x8c6cc0), rgb(0x5f4a9c), rgb(0x5f4a9c)},
	{rgb(0xd6f0cf), rgb(0xbce6bb), rgb(0xfbf09a), rgb(0x4f9f66), rgb(0x2f6b49), rgb(0x2f6b49)},
	{rgb(0xcfe5fb), rgb(0xb2d3f4), rgb(0xf4f9ff), rgb(0x6f8fc9), rgb(0x3c5c9b), rgb(0x3c5c9b)},
	{rgb(0xffeec4), rgb(0xfde0a8), rgb(0xfffaee), rgb(0xde785d), rgb(0x84546b), rgb(0x84546b)},
	{rgb(0x1f2a4d), rgb(0x3a3f7a), rgb(0xe8ecff), rgb(0x5a6cb0), rgb(0x2c3868), rgb(0x2c3868)},
}

// mix returns a blended with b, t of the way to b.
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = min(max(t, 0), 1)
	l := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.RGBA{R: l(a.R, b.R), G: l(a.G, b.G), B: l(a.B, b.B), A: 255}
}

func hexOf(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// hash is a small deterministic mix of two numbers, in [0, 1). The set must
// be the same on every server and every run, so nothing here is random.
func hash(n, salt uint64) float64 {
	x := n*0x9e3779b97f4a7c15 + salt*0xbf58476d1ce4e5b9 + 0x94d049bb133111eb
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return float64(x>>11) / (1 << 53)
}

// placeholderPhoto describes the n-th sample picture.
func placeholderPhoto(n int) Photo {
	shape := shapeCycle[n%len(shapeCycle)]
	dims := originals[shape]
	sc, _ := sceneFor(n)
	return Photo{
		ID:    fmt.Sprintf("sample-%02d", n+1),
		Width: dims[0], Height: dims[1],
		Color:   hexOf(mix(sc.top, sc.bottom, 0.5)),
		Version: "2",
	}
}

// Placeholders is the source of generated pictures: gradients, hills, dunes and
// lakes with no text on them, drawn by the server itself, the same every time, never a real
// photo. It is what the idle wall shows until a photo service is connected.
type Placeholders struct {
	photos []Photo
}

// drawn holds every picture drawn so far, by picture and size. A picture is
// the same bytes on every server and every run, so the cache is the
// process's, not a source's, and each is drawn once however many ask.
var drawn sync.Map // string -> *drawing

// drawing is one picture being drawn, or drawn: the first ask draws it and
// every other waits for the same result.
type drawing struct {
	once  sync.Once
	bytes []byte
	err   error
}

// drawnOnce returns the n-th picture at a size, drawing it on the first ask.
func drawnOnce(n int, size Size) ([]byte, error) {
	d, _ := drawn.LoadOrStore(fmt.Sprintf("%d/%s", n, size), &drawing{})
	e := d.(*drawing) //nolint:forcetypeassert // only drawnOnce stores here
	e.once.Do(func() { e.bytes, e.err = draw(n, size) })
	return e.bytes, e.err
}

// NewPlaceholders builds the sample set. Nothing is drawn until it is asked for.
func NewPlaceholders() *Placeholders {
	p := &Placeholders{photos: make([]Photo, placeholderCount)}
	for n := range p.photos {
		p.photos[n] = placeholderPhoto(n)
	}
	return p
}

// Key names the source.
func (*Placeholders) Key() string { return "placeholder" }

// Album is always the sample set, whatever name was asked for.
func (p *Placeholders) Album(context.Context, string) (Album, error) {
	return Album{State: StatePlaceholder, ID: PlaceholderAlbum, Name: "Sample photos", Photos: append([]Photo(nil), p.photos...)}, nil
}

// Image draws a picture at a size, once: later asks get the same bytes.
func (p *Placeholders) Image(ctx context.Context, id string, size Size) (Image, error) {
	n := slices.IndexFunc(p.photos, func(each Photo) bool { return each.ID == id })
	if n < 0 {
		return Image{}, fmt.Errorf("idle: sample photo %q: %w", id, store.ErrNotFound)
	}
	if err := ctx.Err(); err != nil {
		return Image{}, fmt.Errorf("idle: draw %s: %w", id, err)
	}
	b, err := drawnOnce(n, size)
	if err != nil {
		return Image{}, err
	}
	return Image{Bytes: b, ContentType: "image/jpeg"}, nil
}

// kind is the landscape a picture shows. Each of the 24 is one palette in one
// kind: eight palettes, three kinds.
type kind int

const (
	hills kind = iota
	dunes
	lake
)

// ground is where a kind puts its two ridges and how they roll: the height
// of each as a fraction of the picture, how far it swings and how many
// swells fit across a square picture.
type ground struct {
	farBase, farSwing, farSwells    float64
	nearBase, nearSwing, nearSwells float64
}

var grounds = map[kind]ground{
	hills: {0.58, 0.06, 3.1, 0.74, 0.05, 2.3},
	dunes: {0.62, 0.05, 1.5, 0.78, 0.045, 1.1},
	lake:  {0.50, 0.05, 3.1, 0.93, 0.02, 1.7},
}

// waterLine is where the lake begins, below the far hills.
const waterLine = 0.64

// sceneFor is the n-th picture's palette, nudged a little lighter or darker
// so no two of the 24 match, and the kind of landscape it shows.
func sceneFor(n int) (scene, kind) {
	base := scenes[(n+3*(n/len(scenes)))%len(scenes)]
	k := kind(n / len(scenes) % 3)
	t := (hash(uint64(n)+1, 40) - 0.5) * 0.18 //nolint:gosec // G115: n is an index, never negative
	tone := func(c color.RGBA) color.RGBA {
		if t >= 0 {
			return mix(c, color.RGBA{R: 255, G: 255, B: 255, A: 255}, t)
		}
		return mix(c, color.RGBA{A: 255}, -t)
	}
	return scene{tone(base.top), tone(base.bottom), base.sun, tone(base.far), tone(base.near), tone(base.trees)}, k
}

// draw paints the n-th picture at the size and encodes it. The picture is
// described in fractions of its width and height, so every size is drawn at
// its own resolution from the same shapes and none is a scaled copy.
func draw(n int, size Size) ([]byte, error) {
	photo := placeholderPhoto(n)
	w, h := size.Fit(photo.Width, photo.Height)
	sc, kd := sceneFor(n)
	gr := grounds[kd]
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	aspect := float64(w) / float64(h)
	// Tall pictures roll as much as wide ones, so the swells follow the longer side.
	reach := max(aspect, 1.3)
	seed := uint64(n) + 1 //nolint:gosec // G115: n is an index into the sample set, never negative

	// Where the sun is, how big, and the shape of two ranges of hills.
	sunX, sunY := 0.2+0.6*hash(seed, 1), 0.14+0.2*hash(seed, 2)
	sunR := 0.07 + 0.03*hash(seed, 3)
	phase1, phase2 := hash(seed, 4)*6.28, hash(seed, 5)*6.28
	far := func(u float64) float64 {
		return gr.farBase + gr.farSwing*math.Sin(u*reach*gr.farSwells+phase1) + 0.02*math.Sin(u*reach*gr.farSwells*2.3+phase2)
	}
	near := func(u float64) float64 {
		return gr.nearBase + gr.nearSwing*math.Sin(u*reach*gr.nearSwells+phase2) + 0.015*math.Sin(u*reach*gr.nearSwells*2.6+phase1)
	}

	// Trees: narrow triangles standing on the far range. Dunes have none.
	type tree struct{ x, base, width, height float64 }
	trees := make([]tree, 0, 5)
	if kd != dunes {
		for i := range 5 {
			x := (float64(i) + 0.2 + 0.6*hash(seed, uint64(10+i))) / 5
			trees = append(trees, tree{x: x, base: far(x) + 0.03, width: 0.03 + 0.015*hash(seed, uint64(20+i)), height: 0.1 + 0.07*hash(seed, uint64(30+i))})
		}
	}

	// The lake: water darkening toward the shore, and the sun's reflection.
	waterTop := mix(sc.bottom, sc.far, 0.3)
	waterDeep := mix(sc.far, sc.near, 0.5)

	// The ridges depend only on the column, so they are worked out once.
	farAt, nearAt := make([]float64, w), make([]float64, w)
	for x := range w {
		u := (float64(x) + 0.5) / float64(w)
		farAt[x], nearAt[x] = far(u), near(u)
	}
	fh := float64(h)
	for y := range h {
		v := (float64(y) + 0.5) / fh
		sky := mix(sc.top, sc.bottom, v/0.7)
		// Trees that reach this row.
		var here []tree
		for _, t := range trees {
			if rise := (t.base - v) / t.height; rise > 0 && rise < 1 {
				here = append(here, t)
			}
		}
		for x := range w {
			u := (float64(x) + 0.5) / float64(w)
			px := sky
			if d := math.Hypot((u-sunX)*aspect, v-sunY); d < sunR*2.4+2/fh {
				px = mix(px, sc.sun, 0.28*cover((sunR*2.4-d)*fh))
				px = mix(px, sc.sun, cover((sunR-d)*fh))
			}
			if v > farAt[x]-2/fh {
				px = mix(px, sc.far, cover((v-farAt[x])*fh))
			}
			for _, t := range here {
				rise := (t.base - v) / t.height
				px = mix(px, sc.trees, cover((t.width*(1-rise)/2-math.Abs(u-t.x))*fh*aspect))
			}
			if kd == lake && v > waterLine-2/fh {
				water := mix(waterTop, waterDeep, (v-waterLine)/(1-waterLine))
				px = mix(px, water, cover((v-waterLine)*fh))
				// A soft column of light under the sun, broken into ripples.
				reach := sunR * (0.5 + 2*(v-waterLine))
				col := 1 - math.Abs(u-sunX)*aspect/reach
				if col > 0 && sunY < waterLine {
					ripple := 0.5 + 0.5*math.Sin(v*fh/(fh/90)+hash(seed, 6)*6.28)
					px = mix(px, sc.sun, 0.45*col*ripple*min(1, (v-waterLine)*fh/3))
				}
			}
			if v > nearAt[x]-2/fh {
				px = mix(px, sc.near, cover((v-nearAt[x])*fh))
			}
			img.SetRGBA(x, y, px)
		}
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 94}); err != nil {
		return nil, fmt.Errorf("idle: encode sample %d: %w", n+1, err)
	}
	return out.Bytes(), nil
}

// cover turns a distance in pixels inside an edge into how much of the
// pixel is covered: 0 outside, 1 a pixel in, smooth between.
func cover(pixels float64) float64 { return min(max(pixels+0.5, 0), 1) }

// SampleCount is how many sample pictures there are.
const SampleCount = placeholderCount

// Sample describes the n-th sample picture (0 to SampleCount-1), for the
// stand-in Immich (internal/mock/immich), which serves the same pictures.
func Sample(n int) Photo { return placeholderPhoto(n) }

// SampleImage draws the n-th sample picture at a size, as a JPEG.
func SampleImage(n int, size Size) ([]byte, error) { return drawnOnce(n, size) }
