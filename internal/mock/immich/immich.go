// Package immich is a stand-in for an Immich photo server that anyone can
// run: the few calls internal/idle makes (the albums the key can read, a
// search for an album's photos, and a photo's preview), over made-up pictures drawn
// by the server itself. It holds no real key and no photo, and nothing in it
// reaches the internet. Run it with `make mock` and point the server at it
// with MOCK_IMMICH_URL.
//
// It answers as Immich 3.3.5 and 4.0.1 do where the reader depends on it: the
// key is in the x-api-key header and anything else is a 401, so a real key
// that were sent here by mistake would be refused and never kept; an album
// comes without its assets, which are asked for with POST /search/metadata
// (a filter on albumIds, a size of up to 1000, a cursor for the next page);
// and a key without the permission a route needs is a 403 with Immich's own
// words. APIKey has every permission; KeyWithoutAssetRead has album.read and
// asset.view only, which is what the first version of the reader asked for.
//
// Three albums: "Dashboard", with nine of the sample pictures (three wide,
// three tall, three square, interleaved), "Nothing yet", which has none, and
// "Weekend away", a lopsided one of five (four portrait, one wide).
package immich

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/idle"
)

// APIKey is the only key the stand-in accepts. The app uses it in place of
// the environment's whenever it is rerouted here, so a real key is never
// sent to a stand-in.
const APIKey = idle.StandInAPIKey

// KeyWithoutAssetRead is a second key the stand-in accepts, with album.read
// and asset.view and without asset.read: the search is a 403 for it.
const KeyWithoutAssetRead = "mock-immich-key-without-asset-read"

// KeyWithoutFaceRead is a third key: everything the app needs and not the
// optional face.read, so GET /faces is a 403 for it.
const KeyWithoutFaceRead = "mock-immich-key-without-face-read"

// keyPermissions are the permissions each key the stand-in accepts holds.
var keyPermissions = map[string][]string{
	APIKey:              {"album.read", "asset.read", "asset.view", "face.read"},
	KeyWithoutFaceRead:  {"album.read", "asset.read", "asset.view"},
	KeyWithoutAssetRead: {"album.read", "asset.view"},
}

const (
	dashboardID = "5a1d3c0e-0000-4000-8000-00000000d0a1"
	emptyID     = "5a1d3c0e-0000-4000-8000-00000000e0a2"
	weekendID   = "5a1d3c0e-0000-4000-8000-00000000c0a3"
	// photoCount of the sample set are in the Dashboard album.
	photoCount = 9
)

// assetID is the Immich-shaped id of the n-th sample picture.
func assetID(n int) string { return fmt.Sprintf("a55e7000-0000-4000-8000-%012d", n+1) }

// album is the sample pictures the Dashboard album holds: the first three of
// each shape, taken in turn.
var album = func() []int {
	byShape := map[idle.Shape][]int{}
	for n := range idle.SampleCount {
		p := idle.Sample(n)
		shape := idle.ShapeOf(p.Width, p.Height)
		if len(byShape[shape]) < photoCount/3 {
			byShape[shape] = append(byShape[shape], n)
		}
	}
	out := make([]int, 0, photoCount)
	for i := range photoCount / 3 {
		for _, shape := range []idle.Shape{idle.Wide, idle.Square, idle.Tall} {
			out = append(out, byShape[shape][i])
		}
	}
	return out
}()

// weekend is the lopsided album: five pictures, four of them portrait and one
// wide, taken from the same sample pictures (an Immich picture can be in several albums), so a
// parent can see how a fit copes with a set that is not balanced.
var weekend = func() []int {
	var tall, wide []int
	for n := range idle.SampleCount {
		p := idle.Sample(n)
		switch {
		case idle.ShapeOf(p.Width, p.Height) == idle.Tall:
			tall = append(tall, n)
		case idle.ShapeOf(p.Width, p.Height) == idle.Wide:
			wide = append(wide, n)
		}
	}
	out := append([]int{}, tall[:min(4, len(tall))]...)
	return append(out, wide[len(wide)-min(1, len(wide)):]...)
}()

// contents is what each album holds, and whether there is such an album.
func contents(id string) ([]int, bool) {
	switch id {
	case dashboardID:
		return album, true
	case weekendID:
		return weekend, true
	case emptyID:
		return nil, true
	}
	return nil, false
}

type server struct {
	mux *http.ServeMux

	mu    sync.Mutex
	drawn map[int][]byte
}

// drawn is the picture's preview, painted once. It is the sample set's small
// size: a stand-in has no use for more pixels.
func (s *server) draw(n int) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.drawn[n]; ok {
		return b, nil
	}
	b, err := idle.SampleImage(n, idle.Small)
	if err != nil {
		return nil, fmt.Errorf("immich: draw sample %d: %w", n, err)
	}
	s.drawn[n] = b
	return b, nil
}

// New builds the stand-in. now is unused: nothing in it moves with time.
func New(_ func() time.Time) http.Handler {
	s := &server{mux: http.NewServeMux(), drawn: map[int][]byte{}}
	s.mux.HandleFunc("GET /api/server/ping", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]string{"res": "pong"})
	})
	s.mux.HandleFunc("GET /api/albums", s.keyed("album.read", s.albums))
	s.mux.HandleFunc("GET /api/albums/{id}", s.keyed("album.read", s.album))
	s.mux.HandleFunc("POST /api/search/metadata", s.keyed("asset.read", s.search))
	s.mux.HandleFunc("GET /api/assets/{id}/thumbnail", s.keyed("asset.view", s.thumbnail))
	s.mux.HandleFunc("GET /api/faces", s.keyed("face.read", s.faces))
	return s.mux
}

// faces answers GET /faces?id= for one picture: its faces as boxes in pixels
// with the picture's size, as Immich does. The sample pictures alternate:
// every third has none, the rest have a small face and a larger one, placed
// from the picture's number so the same picture always answers the same.
func (s *server) faces(w http.ResponseWriter, r *http.Request) {
	n := -1
	for i := range 64 {
		if assetID(i) == r.URL.Query().Get("id") {
			n = i
			break
		}
	}
	if n < 0 {
		failure(w, http.StatusBadRequest, "Not found or no asset.read access")
		return
	}
	out := []map[string]any{}
	if n%3 != 2 {
		p := idle.Sample(n)
		box := func(cx, cy, size float64) map[string]any {
			half := size * float64(p.Width) / 2
			return map[string]any{
				"id": fmt.Sprintf("fa5e0000-0000-4000-8000-%012d", n*10+len(out)+1), "imageWidth": p.Width, "imageHeight": p.Height,
				"boundingBoxX1": int(cx*float64(p.Width) - half), "boundingBoxX2": int(cx*float64(p.Width) + half),
				"boundingBoxY1": int(cy*float64(p.Height) - half), "boundingBoxY2": int(cy*float64(p.Height) + half),
				"sourceType": "machine-learning",
			}
		}
		out = append(out, box(0.2, 0.3, 0.05))
		out = append(out, box(0.25+0.05*float64(n%5), 0.35+0.05*float64(n%4), 0.12))
	}
	reply(w, out)
}

// keyed answers 401 for a key that is not one of ours, and 403 for one that
// lacks the permission the route needs, as Immich does.
func (s *server) keyed(permission string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		held, ok := keyPermissions[r.Header.Get("X-Api-Key")]
		if !ok {
			failure(w, http.StatusUnauthorized, "Invalid API key")
			return
		}
		if !slices.Contains(held, permission) {
			failure(w, http.StatusForbidden, "Missing required permission: "+permission)
			return
		}
		next(w, r)
	}
}

func failure(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"message": message, "statusCode": status})
}

func reply(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func (s *server) albums(w http.ResponseWriter, _ *http.Request) {
	reply(w, []map[string]any{
		{"id": dashboardID, "albumName": "Dashboard", "assetCount": photoCount},
		{"id": emptyID, "albumName": "Nothing yet", "assetCount": 0},
		{"id": weekendID, "albumName": "Weekend away", "assetCount": len(weekend), "updatedAt": "2026-11-02T18:30:00.000Z"},
	})
}

// album is one album as Immich 3.3.5 sends it: its count and details, and no
// assets.
func (s *server) album(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("id") {
	case emptyID:
		reply(w, map[string]any{"id": emptyID, "albumName": "Nothing yet", "assetCount": 0})
	case dashboardID:
		reply(w, map[string]any{"id": dashboardID, "albumName": "Dashboard", "assetCount": photoCount})
	case weekendID:
		reply(w, map[string]any{"id": weekendID, "albumName": "Weekend away", "assetCount": len(weekend)})
	default:
		failure(w, http.StatusBadRequest, "Not found or no album.read access")
	}
}

// searchBody is the part of a search request the stand-in reads.
type searchBody struct {
	Filter struct {
		AlbumIDs struct {
			Any []string `json:"any"`
		} `json:"albumIds"`
	} `json:"filter"`
	Size   int    `json:"size"`
	Cursor string `json:"cursor"`
}

// search answers POST /search/metadata for one album: the pictures in pages,
// the cursor of the next in assets.nextCursor and null at the end.
func (s *server) search(w http.ResponseWriter, r *http.Request) {
	var in searchBody
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || len(in.Filter.AlbumIDs.Any) == 0 {
		failure(w, http.StatusBadRequest, "Validation failed")
		return
	}
	if in.Size == 0 {
		in.Size = 250
	}
	if in.Size < 1 || in.Size > 1000 {
		failure(w, http.StatusBadRequest, "Validation failed")
		return
	}
	offset := 0
	if in.Cursor != "" {
		raw, err := base64.StdEncoding.DecodeString(in.Cursor)
		var c struct {
			Offset int `json:"offset"`
		}
		if err != nil || json.Unmarshal(raw, &c) != nil || c.Offset < 0 {
			failure(w, http.StatusBadRequest, "Validation failed")
			return
		}
		offset = c.Offset
	}
	inAlbum, known := contents(in.Filter.AlbumIDs.Any[0])
	if !known {
		failure(w, http.StatusBadRequest, "Not found or no album.read access")
		return
	}
	end := min(offset+in.Size, len(inAlbum))
	items := make([]map[string]any, 0, in.Size)
	for _, n := range inAlbum[min(offset, end):end] {
		p := idle.Sample(n)
		items = append(items, map[string]any{
			"id": assetID(n), "type": "IMAGE", "checksum": "mock-" + p.Version + "-" + strconv.Itoa(n),
			"width": p.Width, "height": p.Height, "isTrashed": false, "visibility": "timeline",
		})
	}
	var next any
	if end < len(inAlbum) {
		raw, _ := json.Marshal(map[string]int{"offset": end})
		next = base64.StdEncoding.EncodeToString(raw)
	}
	reply(w, map[string]any{"assets": map[string]any{"count": len(items), "items": items, "nextCursor": next}})
}

func (s *server) thumbnail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, n := range append(slices.Clone(album), weekend...) {
		if assetID(n) != id {
			continue
		}
		b, err := s.draw(n)
		if err != nil {
			http.Error(w, "could not draw", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(b)
		return
	}
	failure(w, http.StatusNotFound, "Not found")
}
