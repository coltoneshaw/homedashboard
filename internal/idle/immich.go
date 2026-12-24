package idle

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Immich is a family's own photo server (https://immich.app). The idle wall
// reads one album of it.
//
// What is asked of it, from its published OpenAPI document:
//
//	GET  {url}/api/albums                      albums the key can read: id, albumName
//	POST {url}/api/search/metadata             the album's pictures, a page of 250, read up to 12 times (searchPage, searchPages)
//	GET  {url}/api/assets/{id}/thumbnail?size=preview   the picture, JPEG
//
// all with the key in the x-api-key header. The search is
// {"filter":{"albumIds":{"any":[id]},"type":{"eq":"IMAGE"}},"size":1000,"cursor":...}:
// the reply's assets.items are the pictures, newest taken first, and
// assets.nextCursor is the next page's cursor, null at the end. An album's
// own route (GET /albums/{id}) no longer lists its assets, and the search's
// top-level albumIds and page are deprecated, so neither is used. Checked
// against Immich 3.3.5 and 4.0.1, which answer alike. The key needs the
// permissions album.read, asset.read and asset.view, and no more. Nothing is
// ever written to Immich.
//
// One more is optional: face.read, for
//
//	GET  {url}/api/faces?id={assetId}          the faces of one picture: a box in pixels and the picture's size
//
// asked once for each picture the sync has not asked about at its checksum.
// Only the center of the largest box is kept, as fractions of the picture.
// A key without it is refused once and the pictures simply have no focus.
const (
	// ImmichKey names the integration in the environment, the database and
	// the log: INTEGRATION_IMMICH_API_KEY is its key.
	ImmichKey = "immich"
	// StandInAddress is the address the Immich field defaults to when the
	// server was started with MOCK_IMMICH_URL: the app reroutes it there.
	StandInAddress = "http://immich.stand-in"
	// StandInAPIKey is the made-up key the stand-in Immich
	// (internal/mock/immich) accepts, used in place of the real one.
	StandInAPIKey = "mock-immich-key" //nolint:gosec // G101: made up, and the only one the stand-in takes

	// fieldAlbum is the integration's setting that keeps the chosen album's
	// Immich id. Empty means the album is found by the name in the idle
	// settings, which is how it was kept before an album could be picked.
	fieldAlbum = "album"

	immichSyncEvery = time.Hour
	// neutral is the color of a photo whose own could not be worked out.
	neutral = "#777777"
	// maxAlbumPhotos is the most of an album that is kept: more than a wall
	// shows in a year of ten-second slots.
	maxAlbumPhotos = 3000
	// searchPage is the most Immich's search answers with (small, since the
	// client reads at most 4 MiB and each item carries exif), and searchPages
	// the most pages read of one album: past them the rest is left. An album
	// of more than maxAlbumPhotos pictures keeps its newest maxAlbumPhotos
	// (by the date taken, as Immich orders them), and is not an error.
	searchPage  = 250
	searchPages = 12
	// maxUpstreamAlbums is the most albums read from Immich's list: the rest
	// are dropped before anything is sorted, searched or offered. An account
	// with more is not one a family photo server has.
	maxUpstreamAlbums = 2000
	// maxAlbumName is the most runes of an album's name that is kept or shown.
	maxAlbumName = 200
)

// StandIn is how the platform reroutes Immich to its stand-in. Immich has no
// fixed address: a parent types their own. The stand-in is the address the
// field defaults to, and the key is made up, so the real one is never sent to
// it.
var StandIn = home.StandIn{
	Key: ImmichKey, Name: "Immich", Made: "photos", Variable: "MOCK_IMMICH_URL",
	Secrets: map[string]string{"API_KEY": StandInAPIKey},
	Routes:  []home.StandInRoute{{From: StandInAddress}},
}

// Integrations is the outside system the module reads.
func (s *Service) Integrations() []home.Integration {
	field := home.Field{
		Key: "url", Label: "Immich address", Required: true, Address: true,
		Help: "Where your Immich answers, such as http://immich.local:2283. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		field.Default = StandInAddress
	}
	return []home.Integration{{
		Key:    ImmichKey,
		Name:   "Immich",
		Detail: "The photos of one album, on the wall when nobody is touching it.",
		Secrets: []home.Secret{{
			Name: "API_KEY", Label: "API key",
			Help: "Permissions to tick: album.read, asset.read, asset.view. Optional: face.read, so photos crop toward a face. No more.",
		}},
		StandIn: &StandIn,
		// Immich answers 403 for a key that lacks a permission, and 401 for
		// one it does not know.
		Refusals: map[int]string{http.StatusForbidden: home.MissingPermission},
		Fields: []home.Field{field, {
			Key: fieldAlbum, Label: "Album",
			Help:  "The album the wall plays, picked from the list in Admin. Until one is picked, the album named in the idle settings is used.",
			Named: s.pickedAlbum, Valid: s.validAlbum, Resync: true,
		}},
		Check: func(ctx context.Context, conn *outside.Conn) error {
			_, err := s.albums(ctx, conn)
			return err
		},
		Hint: s.hint,
		Sync: &home.Sync{Every: immichSyncEvery, Run: s.pull},
	}}
}

// base is the address a parent gave, made safe to call: an http or https
// address with a host and nothing that could change where a call goes (no
// sign-in in it, no query, no fragment). The error is for the log.
func base(conn *outside.Conn) (string, error) {
	raw := strings.TrimRight(strings.TrimSpace(conn.Setting("url")), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("idle: the immich address is not an http or https address: %w", outside.ErrNotConfigured)
	}
	return raw, nil
}

// call is a GET to Immich with the key: redirects stay on the host the
// parent typed, since the key is sent in a header that a redirect carries.
func call(conn *outside.Conn, root, path string) outside.Call {
	return outside.Call{
		URL:      root + "/api" + path,
		Header:   http.Header{"X-Api-Key": {conn.Secret("API_KEY").Reveal()}},
		Redact:   []outside.Secret{conn.Secret("API_KEY")},
		SameHost: true,
	}
}

// refused says a key Immich turned away, in the words Admin has for a
// connection that has to be made again.
func refused(err error) error {
	if errors.Is(err, outside.ErrRefused) {
		return fmt.Errorf("%w: %w", err, outside.ErrRevoked)
	}
	return err
}

type immichAlbum struct {
	ID         string     `json:"id"`
	Name       string     `json:"albumName"`
	AssetCount int        `json:"assetCount"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}

// immichSearch is the search's answer: a page of an album's pictures and the
// cursor of the next, empty when there is none.
type immichSearch struct {
	Assets struct {
		Items      []immichAsset `json:"items"`
		NextCursor string        `json:"nextCursor"`
	} `json:"assets"`
}

type immichAsset struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Checksum   string `json:"checksum"`
	Thumbhash  string `json:"thumbhash"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Trashed    bool   `json:"isTrashed"`
	Visibility string `json:"visibility"`
	Exif       *struct {
		Width       int         `json:"exifImageWidth"`
		Height      int         `json:"exifImageHeight"`
		Orientation orientation `json:"orientation"`
	} `json:"exifInfo"`
}

// orientation is the EXIF orientation, 1 to 8, which Immich has sent as a
// number and as text.
type orientation int

func (o *orientation) UnmarshalJSON(raw []byte) error {
	n, err := strconv.Atoi(strings.Trim(string(raw), `"`))
	if err != nil {
		n = 0
	}
	*o = orientation(n)
	return nil
}

// albums asks Immich which albums the key can read. It is also the check:
// the cheapest call that proves the address and the key.
func (s *Service) albums(ctx context.Context, conn *outside.Conn) ([]immichAlbum, error) {
	root, err := base(conn)
	if err != nil {
		return nil, err
	}
	c := call(conn, root, "/albums")
	var out []immichAlbum
	if err := conn.JSON(ctx, c, &out); err != nil {
		return nil, fmt.Errorf("idle: list immich albums: %w", refused(err))
	}
	if len(out) > maxUpstreamAlbums {
		out = out[:maxUpstreamAlbums]
	}
	for i := range out {
		out[i].Name = kit.PlainTextMax(out[i].Name, maxAlbumName)
	}
	return out, nil
}

// validAlbum is what a parent may pick: an id of the shape Immich uses, and
// one of the albums the key can see. Anything else is not stored.
func (s *Service) validAlbum(ctx context.Context, conn *outside.Conn, value string) error {
	unknown := home.Refused{Msg: "That album is not in Immich. Pick one from the list."}
	if !validID(value) {
		return unknown
	}
	list, err := s.albums(ctx, conn)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(list, func(a immichAlbum) bool { return a.ID == value }) {
		return unknown
	}
	return nil
}

// findAlbum is the album the wall wants: the one a parent picked, by id, or
// else the one the idle settings name, exactly first and then ignoring case.
// A name that more than one album answers to is ambiguous, and none is taken.
func findAlbum(list []immichAlbum, chosen, name string) (found *immichAlbum, refusal error) {
	if chosen != "" {
		for i := range list {
			if list[i].ID == chosen {
				return &list[i], nil
			}
		}
		return nil, home.Refused{Msg: "The album was not found in Immich. Pick one in Admin."}
	}
	name = kit.PlainTextMax(name, maxAlbumName)
	var exact, folded []int
	for i := range list {
		switch {
		case list[i].Name == name:
			exact = append(exact, i)
		case strings.EqualFold(list[i].Name, name):
			folded = append(folded, i)
		}
	}
	candidates := exact
	if len(candidates) == 0 {
		candidates = folded
	}
	switch len(candidates) {
	case 0:
		return nil, home.Refused{Msg: "The album was not found in Immich. Pick one in Admin."}
	case 1:
		return &list[candidates[0]], nil
	}
	return nil, home.Refused{Msg: fmt.Sprintf("Two albums are called %s. Pick one in Admin.", name)}
}

// pull reads the album named in the settings and keeps what the wall needs.
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	set, err := s.settings(ctx)
	if err != nil {
		return home.SyncReport{}, err
	}
	list, err := s.albums(ctx, conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	found, refusal := findAlbum(list, strings.TrimSpace(conn.Setting(fieldAlbum)), set.Album)
	if refusal != nil {
		// The wanted album is not there to read. What was kept stays and
		// keeps playing; the Sync says why. Only a wall that has never read
		// an album is told there is none.
		if err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
			if _, err := getKeptAlbum(ctx, tx); err == nil || !errors.Is(err, store.ErrNotFound) {
				return err
			}
			return setKeptAlbum(ctx, tx, keptAlbum{Name: set.Album, SyncedAt: s.deps.Clock.Now()})
		}); err != nil {
			return home.SyncReport{}, fmt.Errorf("idle: keep immich album: %w", err)
		}
		return home.SyncReport{}, refusal
	}
	kept := keptAlbum{Found: true, AlbumID: found.ID, Name: found.Name, SyncedAt: s.deps.Clock.Now()}
	root, err := base(conn)
	if err != nil {
		return home.SyncReport{}, err
	}
	assets, err := s.albumAssets(ctx, conn, root, found.ID)
	if err != nil {
		return home.SyncReport{}, err
	}
	photos := keep(assets)
	known, err := listKeptPhotos(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("idle: read kept immich photos: %w", err)
	}
	carryFocus(photos, known)
	report := home.SyncReport{Fetched: len(photos)}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		before, err := listKeptPhotos(ctx, tx)
		if err != nil {
			return err
		}
		report.Changed = changes(before, photos)
		if old, err := getKeptAlbum(ctx, tx); err != nil && !errors.Is(err, store.ErrNotFound) {
			return err
		} else if err != nil || old.Found != kept.Found || old.AlbumID != kept.AlbumID || old.Name != kept.Name {
			report.Changed++
		}
		if err := setKeptAlbum(ctx, tx, kept); err != nil {
			return err
		}
		if err := deleteKeptPhotos(ctx, tx); err != nil {
			return err
		}
		for _, p := range photos {
			if err := addKeptPhoto(ctx, tx, p); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("idle: keep immich album: %w", err)
	}
	report.Summary = fmt.Sprintf("%d photos in the album.", len(photos))
	// The photos are kept and playing. Only now are faces asked about.
	wasRefused := false
	if now, err := getKeptAlbum(ctx, s.deps.DB); err == nil {
		wasRefused = now.FacesRefused
	}
	s.readFaces(ctx, conn, root, photos, wasRefused)
	return report, nil
}

const (
	// maxFaceLooks is the most pictures asked about in one run, and
	// faceBudget the longest the questions go on: whichever comes first ends
	// the run, and the pictures not yet asked wait for the next sync. The
	// pictures are written before any question is asked, so the questions
	// never delay the album, only fill in focus points afterwards, a hundred
	// an hour at most.
	maxFaceLooks = 100
	faceBudget   = time.Minute
)

// immichFace is the part of a face Immich sends that is read: its box and the
// size of the picture it was found in.
type immichFace struct {
	X1          float64 `json:"boundingBoxX1"`
	Y1          float64 `json:"boundingBoxY1"`
	X2          float64 `json:"boundingBoxX2"`
	Y2          float64 `json:"boundingBoxY2"`
	ImageWidth  float64 `json:"imageWidth"`
	ImageHeight float64 `json:"imageHeight"`
}

// focusOfFaces is the center of the largest box as fractions of its picture,
// false when there is no face with a usable box.
func focusOfFaces(faces []immichFace) (x, y float64, ok bool) {
	best := 0.0
	for _, f := range faces {
		w, h := f.X2-f.X1, f.Y2-f.Y1
		if f.ImageWidth <= 0 || f.ImageHeight <= 0 || w <= 0 || h <= 0 || w*h <= best {
			continue
		}
		best = w * h
		x = min(max((f.X1+f.X2)/2/f.ImageWidth, 0), 1)
		y = min(max((f.Y1+f.Y2)/2/f.ImageHeight, 0), 1)
		ok = true
	}
	return x, y, ok
}

// carryFocus gives each photo the focus kept for the same checksum, so a
// sync that asks nothing loses nothing.
func carryFocus(photos, known []keptPhoto) {
	old := make(map[string]keptPhoto, len(known))
	for _, p := range known {
		old[p.AssetID] = p
	}
	for i := range photos {
		p := &photos[i]
		if was, ok := old[p.AssetID]; ok && was.Version == p.Version && was.FocusRead {
			p.Focused, p.FocusX, p.FocusY, p.FocusRead = was.Focused, was.FocusX, was.FocusY, true
		}
	}
}

// readFaces is the second step of a sync, after the photos are kept: it asks
// Immich for the faces of the pictures not yet asked about, at most
// maxFaceLooks of them and for at most faceBudget, and updates only their
// focus. It never fails the sync. When Immich says no (the key lacks the
// optional face.read) or cannot be reached it stops asking; a refusal is
// written to the log when it begins and again when it ends, not at every sync.
func (s *Service) readFaces(ctx context.Context, conn *outside.Conn, root string, photos []keptPhoto, wasRefused bool) {
	ctx, cancel := context.WithTimeout(ctx, faceBudget)
	defer cancel()
	asked, worked, refused := 0, false, false
	for _, p := range photos {
		if p.FocusRead {
			continue
		}
		if asked >= maxFaceLooks || ctx.Err() != nil {
			break
		}
		asked++
		var faces []immichFace
		if err := conn.JSON(ctx, call(conn, root, "/faces?id="+url.QueryEscape(p.AssetID)), &faces); err != nil {
			refused = errors.Is(err, outside.ErrRefused)
			if !refused && ctx.Err() == nil {
				kit.Log(ctx, s.deps.Log).Warn("idle: reading immich faces failed", "err", err)
			}
			break
		}
		worked = true
		x, y, ok := focusOfFaces(faces)
		if err := setKeptFocus(ctx, s.deps.DB, p.AssetID, p.Version, x, y, ok); err != nil {
			kit.Log(ctx, s.deps.Log).Warn("idle: keep immich photo focus failed", "err", err)
			break
		}
	}
	var entry kit.Entry
	switch {
	case refused && !wasRefused:
		entry = kit.Entry{Title: "Immich did not give faces", Detail: "The key lacks face.read, which is optional. Photos play without a focus.", Refused: true}
	case worked && wasRefused:
		entry = kit.Entry{Title: "Immich gives faces again", Detail: "Photos are given a focus as they are asked about.", Quiet: true}
	default:
		return
	}
	entry.Module, entry.Kind = ID, "sync"
	if err := kit.Record(context.WithoutCancel(ctx), s.deps, entry); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("idle: record faces note failed", "err", err)
		return
	}
	if err := setFacesRefused(context.WithoutCancel(ctx), s.deps.DB, refused); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("idle: keep faces refusal failed", "err", err)
	}
}

// albumAssets reads an album's pictures through the search, a page at a time,
// until Immich has no more, enough are kept, or searchPages pages are read.
func (s *Service) albumAssets(ctx context.Context, conn *outside.Conn, root, albumID string) ([]immichAsset, error) {
	var all []immichAsset
	cursor := ""
	for range searchPages {
		page, err := searchAlbum(ctx, conn, root, albumID, searchPage, cursor)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Assets.Items...)
		next := page.Assets.NextCursor
		if next == "" || next == cursor || len(all) >= maxAlbumPhotos {
			break
		}
		cursor = next
	}
	return all, nil
}

// searchAlbum asks Immich for one page of an album's pictures.
func searchAlbum(ctx context.Context, conn *outside.Conn, root, albumID string, size int, cursor string) (immichSearch, error) {
	c := call(conn, root, "/search/metadata")
	c.Method = http.MethodPost
	body := map[string]any{
		"filter": map[string]any{
			"albumIds": map[string]any{"any": []string{albumID}},
			"type":     map[string]any{"eq": "IMAGE"},
		},
		"size": size,
	}
	if cursor != "" {
		body["cursor"] = cursor
	}
	c.Body = body
	var page immichSearch
	if err := conn.JSON(ctx, c, &page); err != nil {
		return immichSearch{}, fmt.Errorf("idle: read immich album: %w", refused(err))
	}
	return page, nil
}

// keep turns an album's assets into what is kept: pictures only, in the
// album's order, each once, with its size and a color.
func keep(assets []immichAsset) []keptPhoto {
	out := make([]keptPhoto, 0, len(assets))
	seen := map[string]bool{}
	for _, a := range assets {
		if a.Type != "IMAGE" || a.Trashed || a.Visibility == "hidden" || a.Visibility == "locked" || seen[a.ID] || len(out) >= maxAlbumPhotos {
			continue
		}
		w, h := a.Width, a.Height
		if a.Exif != nil && (w <= 0 || h <= 0) {
			w, h = a.Exif.Width, a.Exif.Height
			if o := a.Exif.Orientation; o >= 5 && o <= 8 {
				w, h = h, w
			}
		}
		if w <= 0 || h <= 0 || !validID(a.ID) {
			continue
		}
		seen[a.ID] = true
		out = append(out, keptPhoto{AssetID: a.ID, SortOrder: len(out), Width: w, Height: h, Color: averageColor(a.Thumbhash), Version: outside.Clip(a.Checksum, 200)})
	}
	return out
}

// validID is the shape of an id the image route accepts.
func validID(id string) bool {
	if id == "" || len(id) > 64 || id[0] == '-' || id[0] == '_' {
		return false
	}
	for _, r := range id {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
		if !letter && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// changes counts the photos added, taken away or changed between two reads,
// and one more when only the order moved.
func changes(before, after []keptPhoto) int {
	old := make(map[string]keptPhoto, len(before))
	for _, p := range before {
		old[p.AssetID] = p
	}
	n := 0
	for _, p := range after {
		if was, ok := old[p.AssetID]; !ok || was != p {
			n++
		}
		delete(old, p.AssetID)
	}
	return n + len(old)
}

// averageColor is the dominant color of a photo from its ThumbHash (base64,
// a few bytes Immich keeps for the picture): its average, which is the
// first three bytes. Neutral gray when there is none or it is not one.
func averageColor(thumbhash string) string {
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(thumbhash, "="))
	if err != nil || len(raw) < 5 {
		return neutral
	}
	header := int(raw[0]) | int(raw[1])<<8 | int(raw[2])<<16
	l := float64(header&63) / 63
	p := float64((header>>6)&63)/31.5 - 1
	q := float64((header>>12)&63)/31.5 - 1
	b := l - 2.0/3*p
	r := (3*l - b + q) / 2
	g := r - q
	to := func(v float64) int { return int(min(max(v, 0), 1)*255 + 0.5) }
	return fmt.Sprintf("#%02x%02x%02x", to(r), to(g), to(b))
}

// immichSource is the album the last sync kept, with the bytes fetched from
// Immich as they are asked for, through our own route so the key stays here.
type immichSource struct{ s *Service }

// Key names the source.
func (immichSource) Key() string { return ImmichKey }

// Album is what the sync kept, whichever album that is: a pick, a rename or
// a name changed in the settings is not followed until a sync has read the
// album now wanted, so the wall never goes blank while it waits. Only a wall
// that has not read an album, or whose first read found none, is not found.
func (i immichSource) Album(ctx context.Context, name string) (Album, error) {
	// The album row and the photos are written in one transaction but read
	// apart: a swap that lands between the two reads is seen as a changed row
	// (every sync writes its time), and the read is done again, so an answer
	// never carries the photos of one album under the name of another.
	var (
		kept keptAlbum
		rows []keptPhoto
	)
	for range 3 {
		var err error
		if kept, err = getKeptAlbum(ctx, i.s.deps.DB); err != nil {
			return Album{}, fmt.Errorf("idle: kept album: %w", err)
		}
		if !kept.Found {
			return Album{State: StateNotFound, Name: name}, nil
		}
		if rows, err = listKeptPhotos(ctx, i.s.deps.DB); err != nil {
			return Album{}, fmt.Errorf("idle: kept photos: %w", err)
		}
		again, err := getKeptAlbum(ctx, i.s.deps.DB)
		if err != nil {
			return Album{}, fmt.Errorf("idle: kept album: %w", err)
		}
		if again.SyncedAt.Equal(kept.SyncedAt) && again.AlbumID == kept.AlbumID {
			break
		}
	}
	album := Album{State: StatePhotos, ID: kept.AlbumID, Name: kept.Name, Photos: make([]Photo, 0, len(rows))}
	for _, r := range rows {
		album.Photos = append(album.Photos, Photo{ID: r.AssetID, Width: r.Width, Height: r.Height, Color: r.Color, Version: r.Version, Focused: r.Focused, FocusX: r.FocusX, FocusY: r.FocusY})
	}
	if len(album.Photos) == 0 {
		album.State = StateEmpty
	}
	return album, nil
}

// Image fetches the photo's preview from Immich: 1440 pixels on the long
// edge, which is as much as any slot of ours needs but the biggest. At most
// 4 MiB and ten seconds; it must be a JPEG, PNG or WebP.
func (i immichSource) Image(ctx context.Context, id string, _ Size) (Image, error) {
	if !validID(id) {
		return Image{}, fmt.Errorf("idle: immich photo %q: %w", id, store.ErrNotFound)
	}
	conn, err := kit.Connect(ctx, i.s.deps, ImmichKey)
	if err != nil {
		return Image{}, fmt.Errorf("idle: immich image: %w", err)
	}
	return fetchPreview(ctx, conn, id)
}

// fetchPreview is the one place a photo's bytes are asked of Immich, for the
// wall's route and for a parent's preview alike: only a valid id, the
// preview size, at most 4 MiB, and a JPEG, PNG or WebP. Whether the photo
// belongs to the album that is being shown is the caller's check.
func fetchPreview(ctx context.Context, conn *outside.Conn, id string) (Image, error) {
	if !validID(id) {
		return Image{}, fmt.Errorf("idle: immich photo %q: %w", id, store.ErrNotFound)
	}
	root, err := base(conn)
	if err != nil {
		return Image{}, err
	}
	c := call(conn, root, "/assets/"+url.PathEscape(id)+"/thumbnail?size=preview")
	c.Header.Set("Accept", "image/*")
	raw, err := conn.Bytes(ctx, c)
	switch {
	case outside.StatusOf(err) == http.StatusNotFound:
		return Image{}, fmt.Errorf("idle: immich photo %q: %w", id, store.ErrNotFound)
	case err != nil:
		return Image{}, fmt.Errorf("idle: immich image: %w", refused(err))
	}
	kind := http.DetectContentType(raw)
	if kind != "image/jpeg" && kind != "image/png" && kind != "image/webp" {
		return Image{}, fmt.Errorf("idle: immich image was not a picture: %w", outside.ErrUnreachable)
	}
	return Image{Bytes: raw, ContentType: kind}, nil
}

// noPhotosHint is what Admin says beside an Immich whose album holds none.
const noPhotosHint = "Connected. That album has no photos."

// hint tells a parent that a connected Immich gave no photo. It reads only
// what is kept: a sync has found the album (the row says so only then, and a
// Check alone writes none) and kept no photo from it.
func (s *Service) hint(ctx context.Context, _ map[string]string, state string) string {
	if state != kit.IntegrationConnected {
		return ""
	}
	album, err := getKeptAlbum(ctx, s.deps.DB)
	if err != nil || !album.Found {
		return ""
	}
	n, err := store.QueryOne(ctx, s.deps.DB, "count kept immich photos", store.Value[int],
		`SELECT count(*) FROM idle_immich_photos`)
	if err != nil || n > 0 {
		return ""
	}
	return noPhotosHint
}
