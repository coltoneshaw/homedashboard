// Package idle is what the wall shows when nobody is touching it: a collage
// of photos from one album.
//
// Photos come from a Source. Until a photo service is connected that is the
// generated sample set (placeholder.go); Immich is another Source that drops
// in behind the same seam. The service does the rest, whichever source it
// is: it classifies each photo's shape, leaves out what the reader may not
// see (docs/visibility.md), serves the bytes under /idle/photos/{id}/image
// with an etag and cache headers, and keeps the settings. The wall decides
// which photo goes in which slot.
package idle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's key, its topic and the name its settings are kept under.
const ID = "idle"

const (
	topic         = ID
	eventSettings = ID + ".settings.updated"
	// thingPhotos is the photo source as a parent sees it in Visibility; each
	// album is a thing under it.
	thingPhotos = ID + ".photos"
	// cacheControl lets the wall keep an image for an hour before it asks
	// again, and the etag makes the asking cheap.
	cacheControl = "private, max-age=3600"
)

func albumThing(id string) string { return ID + ".album." + id }

// Settings is what a parent can set. The zero value is never used: defaults
// fills every field, and Valid has the last word.
type Settings = wire.IdleSettings

func defaults() Settings {
	return Settings{Album: "Dashboard", SlotSeconds: 10, BigSlotMinutes: 5, FadeSeconds: 2, Shuffle: true, DimPercent: 40}
}

// valid puts anything out of range back to its default.
func valid(s Settings) Settings {
	d := defaults()
	if name := strings.TrimSpace(s.Album); name == "" || len(name) > 80 {
		s.Album = d.Album
	} else {
		s.Album = name
	}
	if s.SlotSeconds < 5 || s.SlotSeconds > 300 {
		s.SlotSeconds = d.SlotSeconds
	}
	if s.BigSlotMinutes < 1 || s.BigSlotMinutes > 60 {
		s.BigSlotMinutes = d.BigSlotMinutes
	}
	if s.FadeSeconds < 0 || s.FadeSeconds > 10 {
		s.FadeSeconds = d.FadeSeconds
	}
	if s.DimPercent < 10 || s.DimPercent > 100 {
		s.DimPercent = d.DimPercent
	}
	return s
}

// Service is the idle photos backend.
type Service struct {
	deps        home.Deps
	placeholder Source
	immich      Source
}

// New builds the service over the sample photos.
func New(deps home.Deps) *Service {
	s := &Service{deps: deps, placeholder: NewPlaceholders()}
	s.immich = immichSource{s: s}
	return s
}

// source is the Source to read now: the sample set until Immich is
// connected, which is to say until a sync of it has read an album once.
func (s *Service) source(ctx context.Context) (Source, error) {
	if _, err := getKeptAlbum(ctx, s.deps.DB); err == nil {
		return s.immich, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, fmt.Errorf("idle: source: %w", err)
	}
	return s.placeholder, nil
}

func (s *Service) settings(ctx context.Context) (Settings, error) {
	raw, err := s.deps.DB.ModuleSettings(ctx, ID)
	if err != nil {
		return Settings{}, fmt.Errorf("idle: settings: %w", err)
	}
	set := defaults()
	if json.Unmarshal(raw, &set) != nil {
		set = defaults()
	}
	return valid(set), nil
}

// Things lists what a parent can hide: the photo source, and the album in it.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	set, err := s.settings(ctx)
	if err != nil {
		return nil, err
	}
	src, err := s.source(ctx)
	if err != nil {
		return nil, err
	}
	album, err := src.Album(ctx, set.Album)
	if err != nil {
		return nil, fmt.Errorf("idle: things: %w", err)
	}
	out := []home.Thing{{ID: thingPhotos, Name: "Idle photos", Open: true}}
	if album.ID != "" {
		out = append(out, home.Thing{ID: albumThing(album.ID), Name: album.Name, Parent: thingPhotos, Open: true})
	}
	return out, nil
}

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-idle-photos", http.MethodGet, "/idle/photos", "The photos the idle wall shows",
		"Idle", auth.CapWall,
		kit.Describe("Every photo of the album the reader may see, with its shape, so the wall can fill its slots. "+
			"`placeholder` while no photo service is connected, `photos`, `empty` for an album with nothing in it, "+
			"`notFound` for no album, or one the reader may not see.")), s.photos)
	image := kit.Op("get-idle-photo-image", http.MethodGet, "/idle/photos/{id}/image", "The bytes of one idle photo",
		"Idle", auth.CapWall,
		kit.Describe("Sized for the slot with `size`. Carries an ETag and answers a conditional request with 304. "+
			"A photo that is not in the album, or that the reader may not see, is 404."))
	// Bytes, not a JSON answer: an <img> follows it as a link, so it is not called.
	image.Responses = map[string]*huma.Response{
		"200": {Description: "The image", Content: map[string]*huma.MediaType{"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}}}},
		"304": {Description: "The screen's copy is current"},
	}
	// Naming the errors keeps them in the document: with its own Responses the
	// operation would otherwise lose the 404 and the 422.
	image.Errors = []int{http.StatusNotFound, http.StatusUnprocessableEntity}
	huma.Register(api, image, s.image)
	s.albumRoutes(api)
	huma.Register(api, kit.Op("get-idle-settings", http.MethodGet, "/idle/settings", "The idle wall's settings",
		"Idle", auth.CapWall), s.getSettings)
	huma.Register(api, kit.Op("put-idle-settings", http.MethodPut, "/idle/settings", "Set the idle wall's album and pace",
		"Idle", auth.CapParent, kit.Describe("Replaces all of them."), kit.Tells(eventSettings, topic)), s.putSettings)
}

type photosOutput struct {
	Body wire.IdlePhotos
}

// visible reads the album and leaves out what the reader may not see: with
// the album hidden, it is as if there were none. It also says whether the
// reader may see the album, which is the same as whether they may be sent
// its name.
func (s *Service) visible(ctx context.Context, set Settings) (Album, bool, error) {
	src, err := s.source(ctx)
	if err != nil {
		return Album{}, false, err
	}
	album, err := src.Album(ctx, set.Album)
	if err != nil {
		return Album{}, false, fmt.Errorf("idle: album: %w", err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return Album{}, false, fmt.Errorf("idle: album: %w", err)
	}
	if !sight.Can(true, chainOf(&album)...) {
		// The id stays, for the chain the wall is asked about; it is not sent.
		return Album{ID: album.ID, State: StateNotFound, Name: album.Name}, false, nil
	}
	return album, true, nil
}

// chainOf is the album as a parent sees it in Visibility: the album, then the
// photo source it is in; with no album, the source alone.
func chainOf(album *Album) []string {
	if album.ID != "" {
		return []string{albumThing(album.ID), thingPhotos}
	}
	return []string{thingPhotos}
}

// wallGetsTheSame says whether a bare wall (an enrolled screen with nobody
// signed in) is answered what this reader was: it asks the same question as
// visible does of the same chain, through the same kit.Sees, for the wall, and
// is true when the two answers are equal. It tells the reader only that the
// wall differs, nothing about who hides what. A failed check fails the
// request: it is never true by default.
func (s *Service) wallGetsTheSame(ctx context.Context, album *Album, readerMay bool) (bool, error) {
	wall, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindDevice})
	if err != nil {
		return false, fmt.Errorf("idle: what the wall sees: %w", err)
	}
	return wall.Can(true, chainOf(album)...) == readerMay, nil
}

// shown is the settings as the reader may be sent them: the album's name is
// the thing a parent can hide, so it is left out for a reader who may not see
// the album.
func shown(set Settings, mayOpen bool) Settings {
	if !mayOpen {
		set.Album = ""
	}
	return set
}

func (s *Service) photos(ctx context.Context, _ *struct{}) (*photosOutput, error) {
	set, err := s.settings(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	album, mayOpen, err := s.visible(ctx, set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	same, err := s.wallGetsTheSame(ctx, &album, mayOpen)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.IdlePhotos{IsSameForWall: same, State: string(album.State), Photos: make([]wire.IdlePhoto, 0, len(album.Photos)), Settings: shown(set, mayOpen)}
	if album.State != StatePlaceholder && album.State != StatePhotos {
		out.Photos = []wire.IdlePhoto{}
	} else {
		for _, p := range album.Photos {
			out.Photos = append(out.Photos, wire.IdlePhoto{
				ID: p.ID, Shape: string(ShapeOf(p.Width, p.Height)), Width: p.Width, Height: p.Height,
				Color: p.Color, URL: "/api/v1/idle/photos/" + p.ID + "/image",
				FocusX: focusOf(p.Focused, p.FocusX), FocusY: focusOf(p.Focused, p.FocusY),
			})
		}
	}
	out.Version = versionOf(string(album.State), album.Photos)
	return &photosOutput{Body: out}, nil
}

// focusOf is a focus fraction for the wire, nil when the photo has none.
func focusOf(set bool, v float64) *float64 {
	if !set {
		return nil
	}
	return &v
}

// versionOf is the same for the same photos and changes with any of them.
func versionOf(state string, photos []Photo) string {
	h := sha256.New()
	h.Write([]byte(state))
	for _, p := range photos {
		h.Write([]byte{0})
		h.Write([]byte(p.ID + "/" + p.Version))
		if p.Focused {
			_, _ = fmt.Fprintf(h, "/%.4f,%.4f", p.FocusX, p.FocusY)
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

type imageInput struct {
	ID          string `path:"id" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$" doc:"The photo's id."`
	Size        string `query:"size" enum:"small,medium,large" default:"medium" doc:"How big: 480, 1280 or 2400 pixels on the long edge."`
	IfNoneMatch string `header:"If-None-Match" doc:"The ETag the screen already has."`
}

type imageOutput struct {
	Status       int
	ContentType  string `header:"Content-Type"`
	ETag         string `header:"ETag"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

func (s *Service) image(ctx context.Context, in *imageInput) (*imageOutput, error) {
	set, err := s.settings(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	album, _, err := s.visible(ctx, set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Only a photo of the album, whatever the source could be asked for.
	i := slices.IndexFunc(album.Photos, func(p Photo) bool { return p.ID == in.ID })
	if i < 0 || (album.State != StatePlaceholder && album.State != StatePhotos) {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("idle: photo %q: %w", in.ID, store.ErrNotFound))
	}
	size := Size(in.Size)
	src, err := s.source(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	etag := etagOf(src.Key(), album.Photos[i], size)
	if matches(in.IfNoneMatch, etag) {
		return &imageOutput{Status: http.StatusNotModified, ETag: etag, CacheControl: cacheControl}, nil
	}
	img, err := src.Image(ctx, in.ID, size)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &imageOutput{Status: http.StatusOK, ContentType: img.ContentType, ETag: etag, CacheControl: cacheControl, Body: img.Bytes}, nil
}

// etagOf names the bytes of one photo at one size, without reading them.
func etagOf(source string, p Photo, size Size) string {
	sum := sha256.Sum256([]byte(source + "/" + p.ID + "/" + p.Version + "/" + string(size)))
	return `"` + hex.EncodeToString(sum[:])[:20] + `"`
}

// matches reports whether an If-None-Match header names the etag: one of a
// list, weak or strong, or `*`.
func matches(header, etag string) bool {
	for _, each := range strings.Split(header, ",") {
		each = strings.TrimPrefix(strings.TrimSpace(each), "W/")
		if each == "*" || each == etag {
			return true
		}
	}
	return false
}

type settingsOutput struct {
	Body Settings
}

func (s *Service) getSettings(ctx context.Context, _ *struct{}) (*settingsOutput, error) {
	set, err := s.settings(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	_, mayOpen, err := s.visible(ctx, set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &settingsOutput{Body: shown(set, mayOpen)}, nil
}

type putSettingsInput struct {
	Body Settings
}

func (s *Service) putSettings(ctx context.Context, in *putSettingsInput) (*settingsOutput, error) {
	if strings.TrimSpace(in.Body.Album) == "" {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Give the album a name."))
	}
	set := valid(in.Body)
	before, err := s.settings(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	raw, err := json.Marshal(set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("idle: settings: %w", err))
	}
	if err := s.deps.DB.ModuleSettingsSet(ctx, ID, raw); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("idle: settings: %w", err))
	}
	if before.Album != set.Album {
		// The kept album is the old one. Read the new one now rather than at
		// the next hour. Not being set up is no reason to refuse the write.
		if err := kit.Sync(ctx, s.deps, ImmichKey, kit.CauseManual); err != nil && !errors.Is(err, outside.ErrNotConfigured) {
			kit.Log(ctx, s.deps.Log).Warn("idle: reading the new album failed", "err", err)
		}
	}
	return &settingsOutput{Body: set}, nil
}
