package idle

import (
	"context"
)

// State is what a source says about the album it was asked for.
type State string

// The states of an album. Placeholder is for a source that is not a real
// photo service: the generated sample set.
const (
	StatePlaceholder State = "placeholder"
	StatePhotos      State = "photos"
	StateEmpty       State = "empty"
	StateNotFound    State = "notFound"
)

// Shape is the slot a photo may go in.
type Shape string

// The three shapes the wall has slots for.
const (
	Wide   Shape = "wide"
	Tall   Shape = "tall"
	Square Shape = "square"
)

// ShapeOf classifies a photo by its dimensions: wider than 1.2 to 1 is
// wide, taller than 1 to 1.2 is tall, anything between is square. Every
// source uses it, so a photo is the same shape whichever service it is from.
func ShapeOf(width, height int) Shape {
	switch {
	case width <= 0 || height <= 0:
		return Square
	case width*10 > height*12:
		return Wide
	case height*10 > width*12:
		return Tall
	default:
		return Square
	}
}

// Size is how big an image the wall asks for.
type Size string

// The sizes the wall may ask for.
const (
	Small  Size = "small"
	Medium Size = "medium"
	Large  Size = "large"
)

// LongEdge is the longest side of the image in pixels. An image is never
// scaled up past the original.
func (s Size) LongEdge() int {
	switch s {
	case Small:
		return 480
	case Large:
		return 2400
	default:
		return 1280
	}
}

// Fit returns the size an original of width by height comes in at this size.
func (s Size) Fit(width, height int) (fitWidth, fitHeight int) {
	longest := max(width, height)
	if longest <= s.LongEdge() || longest <= 0 {
		return width, height
	}
	scaled := func(side int) int { return max(1, (side*s.LongEdge()+longest/2)/longest) }
	return scaled(width), scaled(height)
}

// Photo is one picture in an album.
type Photo struct {
	// ID is opaque and stable, and safe in an address.
	ID string
	// Width and Height are the original's.
	Width, Height int
	// Color is the dominant color, "#rrggbb".
	Color string
	// Version changes when the bytes behind the ID do (a checksum, say). It
	// is what the etag is made from.
	Version string
	// Focused says FocusX and FocusY are set: where the picture's main face
	// is, as fractions of its width and height, 0 to 1.
	Focused        bool
	FocusX, FocusY float64
}

// Album is what a source has under a name.
type Album struct {
	// State says what was found.
	State State
	// ID names the album for good, for a parent's visibility rule.
	// Empty when there is none.
	ID string
	// Name is what a parent reads.
	Name string
	// Photos are in the album's own order.
	Photos []Photo
}

// Image is the bytes of one photo at one size.
type Image struct {
	Bytes       []byte
	ContentType string
}

// Source is where photos come from. The service picks one and does the rest:
// shapes, who may see what, addresses, etags and cache headers. The
// placeholders are the first; Immich is the second, reading its album on its
// sync and fetching bytes on demand, with its key never leaving the server.
type Source interface {
	// Key names the source: "placeholder", "immich".
	Key() string
	// Album finds the album called name. Without one it answers State
	// NotFound; with none in it, Empty. It never fails for either.
	Album(ctx context.Context, name string) (Album, error)
	// Image returns the bytes of a photo of the album at a size. A photo
	// the source does not have is a wrapped store.ErrNotFound.
	Image(ctx context.Context, id string, size Size) (Image, error)
}
