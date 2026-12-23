package idle

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	// maxAlbumChoices is the most albums the picker lists; more is said by
	// More, and the rest are not offered.
	maxAlbumChoices = 200
	// previewPhotos is how many photos a preview shows.
	previewPhotos = 6
	// previewRoute is where a preview's bytes come from, under the album.
	previewRoute = "/integrations/" + ImmichKey + "/albums/{id}/preview"
)

// chosenAlbum is the Immich id a parent picked, empty when none was: the
// album is then the one the idle settings name (how it was kept before an
// album could be picked), which the next sync resolves to an id.
func (s *Service) chosenAlbum(ctx context.Context) (string, error) {
	kept, err := s.deps.DB.Integration(ctx, ImmichKey)
	if err != nil {
		return "", fmt.Errorf("idle: chosen album: %w", err)
	}
	return strings.TrimSpace(kept.Settings[fieldAlbum]), nil
}

// pickedAlbum says what Admin shows for the album field: the album the last
// sync kept, with how many photos the wall has from it. With a value set, it
// has to be that album; with none, it is the one the name found.
func (s *Service) pickedAlbum(ctx context.Context, value string) (name string, count int, ok bool) {
	kept, err := getKeptAlbum(ctx, s.deps.DB)
	if err != nil || !kept.Found || (value != "" && kept.AlbumID != value) {
		return "", 0, false
	}
	photos, err := listKeptPhotos(ctx, s.deps.DB)
	if err != nil {
		return "", 0, false
	}
	return kept.Name, len(photos), true
}

// routes are the integration's own endpoints, beside the platform's under
// /integrations/{key}: the picker's list and a preview, parents only.
func (s *Service) albumRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-immich-albums", http.MethodGet, "/integrations/"+ImmichKey+"/albums",
		"The albums Immich's key can see", "Integrations", auth.CapParent,
		kit.Describe("Asks Immich through the stored address. Answers 200 with state connected and the albums, sorted by "+
			"name (at most 200; more is true when there were more), or with the same states as a connection test: "+
			"notSetUp, wrongKey, missingPermission (missing names it) or unreachable. Never Immich's own words.")), s.listAlbums)
	huma.Register(api, kit.Op("get-immich-album-preview", http.MethodGet, previewRoute,
		"Up to six photos of an Immich album", "Integrations", auth.CapParent,
		kit.Describe("The album's newest photos, so a parent can see what picking it would play, with urls under this "+
			"route. Nothing is kept. 404 for an id that is not an album the key sees. The same states as the list otherwise.")), s.preview)
	image := kit.Op("get-immich-album-preview-image", http.MethodGet, previewRoute+"/photos/{photoId}/image",
		"The bytes of one photo of a preview", "Integrations", auth.CapParent,
		kit.Describe("Only a photo among the preview's six; any other id is 404."))
	image.Responses = map[string]*huma.Response{
		"200": {Description: "The image", Content: map[string]*huma.MediaType{"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}}}},
		"304": {Description: "The screen's copy is current"},
	}
	image.Errors = []int{http.StatusNotFound}
	huma.Register(api, image, s.previewImage)
}

// stateOf turns a failed ask into the words of a connection test. ok is
// false for an error that is not about the connection (a cancelled request).
func (s *Service) stateOf(ctx context.Context, err error) (state, missing string, ok bool) {
	if errors.Is(err, outside.ErrNotConfigured) {
		return "notSetUp", "", true
	}
	if errors.Is(err, store.ErrNotFound) || kit.ClientLeft(ctx, err) {
		return "", "", false
	}
	integration, found := kit.IntegrationOf(s.deps, ImmichKey)
	if !found {
		return "", "", false
	}
	state, missing = kit.FailureOf(&integration, err)
	return state, missing, true
}

type albumsOutput struct{ Body wire.IdleAlbums }

func (s *Service) listAlbums(ctx context.Context, _ *struct{}) (*albumsOutput, error) {
	out := &albumsOutput{Body: wire.IdleAlbums{State: "connected", Albums: []wire.IdleAlbum{}}}
	conn, err := kit.Connect(ctx, s.deps, ImmichKey)
	var list []immichAlbum
	if err == nil {
		list, err = s.albums(ctx, conn)
	}
	if err != nil {
		state, missing, ok := s.stateOf(ctx, err)
		if !ok {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		kit.Log(ctx, s.deps.Log).Warn("idle: listing immich albums failed", "state", state, "err", err)
		out.Body.State, out.Body.Missing = state, missing
		return out, nil
	}
	slices.SortStableFunc(list, func(a, b immichAlbum) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	if len(list) > maxAlbumChoices {
		list, out.Body.More = list[:maxAlbumChoices], true
	}
	for _, a := range list {
		if !validID(a.ID) {
			continue
		}
		out.Body.Albums = append(out.Body.Albums, wire.IdleAlbum{ID: a.ID, Name: a.Name, Count: a.AssetCount, UpdatedAt: a.UpdatedAt})
	}
	return out, nil
}

type previewInput struct {
	ID string `path:"id" minLength:"1" maxLength:"64" doc:"The album's Immich id."`
}

type previewOutput struct{ Body wire.IdlePreview }

// previewOf reads the first photos of an album the key can see. The album is
// looked up in the key's own list first, so an id that is not one of them is
// store.ErrNotFound whatever Immich would say to it.
func (s *Service) previewOf(ctx context.Context, conn *outside.Conn, albumID string) ([]immichAsset, error) {
	if !validID(albumID) {
		return nil, fmt.Errorf("idle: album %q: %w", albumID, store.ErrNotFound)
	}
	list, err := s.albums(ctx, conn)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(list, func(a immichAlbum) bool { return a.ID == albumID }) {
		return nil, fmt.Errorf("idle: album %q: %w", albumID, store.ErrNotFound)
	}
	root, err := base(conn)
	if err != nil {
		return nil, err
	}
	page, err := searchAlbum(ctx, conn, root, albumID, previewPhotos, "")
	if err != nil {
		return nil, err
	}
	kept := keep(page.Assets.Items)
	byID := map[string]immichAsset{}
	for _, a := range page.Assets.Items {
		byID[a.ID] = a
	}
	out := make([]immichAsset, 0, previewPhotos)
	for _, k := range kept {
		if len(out) < previewPhotos {
			out = append(out, byID[k.AssetID])
		}
	}
	return out, nil
}

func (s *Service) preview(ctx context.Context, in *previewInput) (*previewOutput, error) {
	out := &previewOutput{Body: wire.IdlePreview{State: "connected", Photos: []wire.IdlePhoto{}}}
	conn, err := kit.Connect(ctx, s.deps, ImmichKey)
	var assets []immichAsset
	if err == nil {
		assets, err = s.previewOf(ctx, conn, in.ID)
	}
	if err != nil {
		state, missing, ok := s.stateOf(ctx, err)
		if !ok {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		kit.Log(ctx, s.deps.Log).Warn("idle: previewing an immich album failed", "state", state, "err", err)
		out.Body.State, out.Body.Missing = state, missing
		return out, nil
	}
	for _, p := range keep(assets) {
		out.Body.Photos = append(out.Body.Photos, wire.IdlePhoto{
			ID: p.AssetID, Shape: string(ShapeOf(p.Width, p.Height)), Width: p.Width, Height: p.Height, Color: p.Color,
			URL: "/api/v1/integrations/" + ImmichKey + "/albums/" + in.ID + "/preview/photos/" + p.AssetID + "/image",
		})
	}
	return out, nil
}

type previewImageInput struct {
	ID          string `path:"id" minLength:"1" maxLength:"64" doc:"The album's Immich id."`
	PhotoID     string `path:"photoId" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$" doc:"The photo's id."`
	IfNoneMatch string `header:"If-None-Match" doc:"The ETag the screen already has."`
}

// previewImage serves a photo only when it is among the album's preview: the
// same fetch, caps and type check as the wall's route (fetchPreview), and
// never an asset id on its own.
func (s *Service) previewImage(ctx context.Context, in *previewImageInput) (*imageOutput, error) {
	conn, err := kit.Connect(ctx, s.deps, ImmichKey)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("idle: preview image: %w", err))
	}
	assets, err := s.previewOf(ctx, conn, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	i := slices.IndexFunc(keep(assets), func(p keptPhoto) bool { return p.AssetID == in.PhotoID })
	if i < 0 {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("idle: photo %q: %w", in.PhotoID, store.ErrNotFound))
	}
	p := keep(assets)[i]
	etag := etagOf("preview", Photo{ID: p.AssetID, Version: p.Version}, Medium)
	if matches(in.IfNoneMatch, etag) {
		return &imageOutput{Status: http.StatusNotModified, ETag: etag, CacheControl: cacheControl}, nil
	}
	img, err := fetchPreview(ctx, conn, p.AssetID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &imageOutput{Status: http.StatusOK, ContentType: img.ContentType, ETag: etag, CacheControl: cacheControl, Body: img.Bytes}, nil
}
