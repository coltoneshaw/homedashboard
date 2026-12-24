package idle

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestShapeOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		width, height int
		want          Shape
	}{
		{2400, 1500, Wide},
		{1920, 1080, Wide},
		{1201, 1000, Wide},
		{1200, 1000, Square}, // exactly 1.2 is still square: wide is more than 1.2
		{1000, 1000, Square},
		{1000, 1200, Square},
		{1000, 1201, Tall},
		{1080, 1920, Tall},
		{0, 0, Square},
		{-5, 10, Square},
	} {
		t.Run(fmt.Sprintf("%dx%d", c.width, c.height), func(t *testing.T) {
			t.Parallel()
			if got := ShapeOf(c.width, c.height); got != c.want {
				t.Fatalf("ShapeOf(%d, %d) = %s, want %s", c.width, c.height, got, c.want)
			}
		})
	}
}

func TestSizeFit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		size          Size
		width, height int
		w, h          int
	}{
		{"wide small", Small, 2400, 1500, 480, 300},
		{"tall small", Small, 1500, 2400, 300, 480},
		{"square medium", Medium, 1800, 1800, 1280, 1280},
		{"wide large is the original", Large, 2400, 1500, 2400, 1500},
		{"never scaled up", Large, 800, 600, 800, 600},
		{"unknown size is medium", Size("huge"), 2400, 1500, 1280, 800},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if w, h := c.size.Fit(c.width, c.height); w != c.w || h != c.h {
				t.Fatalf("Fit(%d, %d) = %d x %d, want %d x %d", c.width, c.height, w, h, c.w, c.h)
			}
		})
	}
}

// The sample set is what the wall rotates, so its makeup is fixed: more
// pictures than slots, in the wall's mix, each told apart by id and drawn
// the same way every time.
func TestThePlaceholderSet(t *testing.T) {
	t.Parallel()
	p := NewPlaceholders()
	album, err := p.Album(t.Context(), "anything")
	if err != nil {
		t.Fatal(err)
	}
	if album.State != StatePlaceholder || album.ID != PlaceholderAlbum || len(album.Photos) != 24 {
		t.Fatalf("the album: %s %s with %d photos", album.State, album.ID, len(album.Photos))
	}
	counts := map[Shape]int{}
	ids := map[string]bool{}
	for _, photo := range album.Photos {
		counts[ShapeOf(photo.Width, photo.Height)]++
		if ids[photo.ID] {
			t.Errorf("%s is twice in the set", photo.ID)
		}
		ids[photo.ID] = true
		if len(photo.Color) != 7 || photo.Color[0] != '#' {
			t.Errorf("%s: color %q", photo.ID, photo.Color)
		}
	}
	if counts[Wide] != 9 || counts[Tall] != 6 || counts[Square] != 9 {
		t.Fatalf("shapes: %v", counts)
	}
	// A fresh drawing is the same as the shared one, byte for byte. Drawing
	// again skips the cache, which would make two asks trivially equal.
	first, err := p.Image(t.Context(), "sample-03", Small)
	if err != nil {
		t.Fatal(err)
	}
	second, err := draw(2, Small)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes, second) {
		t.Error("two drawings differ")
	}
	a, _ := p.Image(t.Context(), "sample-01", Small)
	b, _ := p.Image(t.Context(), "sample-02", Small)
	if bytes.Equal(a.Bytes, b.Bytes) {
		t.Error("two pictures are the same")
	}
	if _, err := p.Image(t.Context(), "nope", Small); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an unknown photo: %v", err)
	}
}

// Every size of every shape decodes as a JPEG of the size asked for.
func TestPlaceholderImagesHaveTheirSize(t *testing.T) {
	t.Parallel()
	p := NewPlaceholders()
	for _, c := range []struct {
		id   string
		size Size
		w, h int
	}{
		{"sample-01", Small, 480, 300},
		{"sample-01", Medium, 1280, 800},
		{"sample-03", Small, 300, 480},
		{"sample-02", Small, 480, 480},
		// One full-size picture is drawn, so the real path runs. The other
		// shapes at Large are Fit's arithmetic, which TestSizeFit holds.
		{"sample-01", Large, 2400, 1500},
	} {
		t.Run(c.id+"/"+string(c.size), func(t *testing.T) {
			t.Parallel()
			img, err := p.Image(t.Context(), c.id, c.size)
			if err != nil {
				t.Fatal(err)
			}
			if img.ContentType != "image/jpeg" {
				t.Fatalf("content type %q", img.ContentType)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(img.Bytes))
			if err != nil {
				t.Fatal(err)
			}
			if got := decoded.Bounds(); got != image.Rect(0, 0, c.w, c.h) {
				t.Fatalf("size %v, want %d x %d", got, c.w, c.h)
			}
		})
	}
}

// No two of the 24 are the same picture.
func TestPlaceholdersAreAllDifferent(t *testing.T) {
	t.Parallel()
	p := NewPlaceholders()
	seen := map[string]string{}
	for n := range placeholderCount {
		id := placeholderPhoto(n).ID
		img, err := p.Image(t.Context(), id, Small)
		if err != nil {
			t.Fatal(err)
		}
		if other, dup := seen[string(img.Bytes)]; dup {
			t.Errorf("%s and %s are the same picture", id, other)
		}
		seen[string(img.Bytes)] = id
	}
}
