// Package immich is a stand-in for an Immich photo server that anyone can
// run: the few calls internal/idle makes (the albums the key can read, one
// album with its photos, and a photo's preview), over made-up pictures drawn
// by the server itself. It holds no real key and no photo, and nothing in it
// reaches the internet. Run it with `make mock` and point the server at it
// with MOCK_IMMICH_URL.
//
// It answers as Immich does where the reader depends on it: the key is in
// the x-api-key header and anything else is a 401, so a real key that were
// sent here by mistake would be refused and never kept.
//
// Two albums: "Dashboard", with nine of the sample pictures (three wide,
// three tall, three square, interleaved), and "Nothing yet", which has none.
package immich

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/idle"
)

// APIKey is the only key the stand-in accepts. The app uses it in place of
// the environment's whenever it is rerouted here, so a real key is never
// sent to a stand-in.
const APIKey = "mock-immich-key" //nolint:gosec // G101: made up, and the only one the stand-in takes

const (
	dashboardID = "5a1d3c0e-0000-4000-8000-00000000d0a1"
	emptyID     = "5a1d3c0e-0000-4000-8000-00000000e0a2"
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
	s.mux.HandleFunc("GET /api/albums", s.keyed(s.albums))
	s.mux.HandleFunc("GET /api/albums/{id}", s.keyed(s.album))
	s.mux.HandleFunc("GET /api/assets/{id}/thumbnail", s.keyed(s.thumbnail))
	return s.mux
}

func (s *server) keyed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != APIKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"Invalid API key","statusCode":401}`))
			return
		}
		next(w, r)
	}
}

func reply(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func (s *server) albums(w http.ResponseWriter, _ *http.Request) {
	reply(w, []map[string]any{
		{"id": dashboardID, "albumName": "Dashboard", "assetCount": photoCount},
		{"id": emptyID, "albumName": "Nothing yet", "assetCount": 0},
	})
}

func (s *server) album(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("id") {
	case emptyID:
		reply(w, map[string]any{"id": emptyID, "albumName": "Nothing yet", "assetCount": 0, "assets": []any{}})
	case dashboardID:
		assets := make([]map[string]any, 0, photoCount)
		for _, n := range album {
			p := idle.Sample(n)
			assets = append(assets, map[string]any{
				"id": assetID(n), "type": "IMAGE", "checksum": "mock-" + p.Version + "-" + strconv.Itoa(n),
				"width": p.Width, "height": p.Height, "isTrashed": false, "visibility": "timeline",
			})
		}
		reply(w, map[string]any{"id": dashboardID, "albumName": "Dashboard", "assetCount": photoCount, "assets": assets})
	default:
		http.Error(w, `{"message":"Not found","statusCode":400}`, http.StatusBadRequest)
	}
}

func (s *server) thumbnail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	for _, n := range album {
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
	http.Error(w, strings.TrimSpace(`{"message":"Not found","statusCode":404}`), http.StatusNotFound)
}
