package wire

import "time"

// IdlePhoto is one picture the idle wall may show. The bytes are not here:
// the wall asks for them at URL, in the size its slot needs.
type IdlePhoto struct {
	// ID names the photo for good, in a form that is safe in an address.
	ID string `json:"id" doc:"Opaque and stable for as long as it is the same photo."`
	// Shape says which slot it may go in: a photo only goes in a slot of its own shape.
	Shape string `json:"shape" enum:"wide,tall,square" tstype:"'wide' | 'tall' | 'square'"`
	// Width and Height are the original's, in pixels, so a slot can be sized before the image is in.
	Width  int `json:"width" minimum:"1"`
	Height int `json:"height" minimum:"1"`
	// Color is the photo's dominant color, "#rrggbb": the slot's background until the image is in and during the fade.
	Color string `json:"color" pattern:"^#[0-9a-f]{6}$"`
	// URL is where the bytes are. Add ?size=small, medium or large.
	URL string `json:"url" doc:"Add ?size=small|medium|large."`
	// FocusX and FocusY are where the photo's main face is, as fractions of its width and height, when the photo
	// service knows. A slot that crops the photo keeps this point in view. Both are set or neither is.
	FocusX *float64 `json:"focusX,omitempty" minimum:"0" maximum:"1" doc:"Left to right, 0 to 1. Absent when no face was found."`
	FocusY *float64 `json:"focusY,omitempty" minimum:"0" maximum:"1" doc:"Top to bottom, 0 to 1. Absent when no face was found."`
}

// IdleSettings is what a parent sets for the idle wall.
type IdleSettings struct {
	// Album is the name of the album the photos come from.
	Album string `json:"album" minLength:"1" maxLength:"80" doc:"The album's name. Default Dashboard."`
	// SlotSeconds is how often one slot changes to a new photo.
	SlotSeconds int `json:"slotSeconds" minimum:"5" maximum:"300" doc:"Default 10."`
	// BigSlotMinutes is how often the big slot changes.
	BigSlotMinutes int `json:"bigSlotMinutes" minimum:"1" maximum:"60" doc:"Default 5."`
	// FadeSeconds is how long a change takes.
	FadeSeconds int `json:"fadeSeconds" minimum:"0" maximum:"10" doc:"Default 2."`
	// Shuffle plays the photos in a random order, none twice until all were shown. Off plays them in the album's order.
	Shuffle bool `json:"shuffle" doc:"Default true."`
	// DimPercent is how bright the photos play: 100 is full brightness, 10 the darkest.
	DimPercent int `json:"dimPercent" minimum:"10" maximum:"100" default:"40" doc:"Dim photos to this percent of full brightness. 100 is no dimming. Default 40."`
}

// IdlePhotos is the response of GET /api/v1/idle/photos: what the idle wall
// shows now.
type IdlePhotos struct {
	// IsSameForWall is true only when a wall with nobody signed in is answered
	// the same state, photos, album name and pace as this reader. A screen may
	// keep this answer across a sign-out only when it is true. False says the
	// wall differs, and nothing about who hides what.
	IsSameForWall bool `json:"isSameForWall"`
	// State is what the wall draws: the sample set while no photo service is
	// connected, the album's photos, an album with nothing in it, or no album
	// the reader may see.
	State string `json:"state" enum:"placeholder,photos,empty,notFound" tstype:"'placeholder' | 'photos' | 'empty' | 'notFound'"`
	// Photos is every photo of the album, none for empty and notFound.
	Photos []IdlePhoto `json:"photos"`
	// Settings are the album's name and the pace of the rotation.
	Settings IdleSettings `json:"settings"`
	// Version changes when the set of photos does.
	Version string `json:"version" doc:"The same while the photos are the same, so a screen can skip a redraw."`
}

// IdleAlbum is one album of the photo server, as a parent picks from a list.
type IdleAlbum struct {
	ID    string `json:"id" doc:"The photo server's id for the album."`
	Name  string `json:"name" maxLength:"200" doc:"Cleaned of control characters and cut to 200 characters."`
	Count int    `json:"count" minimum:"0" doc:"How many items it has, as the photo server counts."`
	// UpdatedAt is when the album last changed, when the server says.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// IdleAlbums is the response of GET /api/v1/integrations/immich/albums.
type IdleAlbums struct {
	// State is what asking found: the same words as a connection test.
	State string `json:"state" enum:"connected,not_set_up,wrong_key,missing_permission,unreachable" tstype:"'connected' | 'not_set_up' | 'wrong_key' | 'missing_permission' | 'unreachable'"`
	// Missing names the permission the key lacks, when the server said.
	Missing string `json:"missing,omitempty"`
	// Albums are sorted by name, at most 200.
	Albums []IdleAlbum `json:"albums"`
	// More is true when there were more albums than the list holds.
	More bool `json:"more"`
}

// IdlePreview is the response of GET /api/v1/integrations/immich/albums/{id}/preview.
type IdlePreview struct {
	State   string `json:"state" enum:"connected,not_set_up,wrong_key,missing_permission,unreachable" tstype:"'connected' | 'not_set_up' | 'wrong_key' | 'missing_permission' | 'unreachable'"`
	Missing string `json:"missing,omitempty"`
	// Photos are up to 6 of the album's newest, with urls through our own route.
	Photos []IdlePhoto `json:"photos"`
}
