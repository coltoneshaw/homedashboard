package idle_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
)

// sideways is a throwaway portrait shot with the phone turned: the camera
// stored 4000 across and 3000 down and wrote EXIF orientation 6, so every
// viewer (Immich's preview, the browser) shows it 3000 across and 4000 down.
// Immich finds faces on the shown picture, so a face box is in those pixels
// and its imageWidth and imageHeight are the shown size.
type sideways struct {
	id                      string
	isTopLevel              bool // the search carries width and height (already as shown)
	x1, y1, x2, y2          float64
	wantX, wantY            float64
	wantWidth, wantHeight   int
	wantShape               string
	exifWidth, exifHeight   int
	imageWidth, imageHeight int
}

func sidewaysStandIn(t *testing.T, photos []sideways) *httptest.Server {
	t.Helper()
	inner := quickHandler(t)
	reply := func(w http.ResponseWriter, body any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/albums", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, []map[string]any{{"id": "side-album", "albumName": "Dashboard", "assetCount": len(photos)}})
	})
	mux.HandleFunc("GET /api/albums/{id}", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"id": "side-album", "albumName": "Dashboard", "assetCount": len(photos)})
	})
	mux.HandleFunc("POST /api/search/metadata", func(w http.ResponseWriter, _ *http.Request) {
		items := make([]map[string]any, 0, len(photos))
		for _, p := range photos {
			item := map[string]any{
				"id": p.id, "type": "IMAGE", "checksum": "sum-" + p.id, "isTrashed": false, "visibility": "timeline",
				"exifInfo": map[string]any{"exifImageWidth": p.exifWidth, "exifImageHeight": p.exifHeight, "orientation": "6"},
			}
			if p.isTopLevel {
				item["width"], item["height"] = p.imageWidth, p.imageHeight
			}
			items = append(items, item)
		}
		reply(w, map[string]any{"assets": map[string]any{"count": len(items), "items": items, "nextCursor": nil}})
	})
	mux.HandleFunc("GET /api/faces", func(w http.ResponseWriter, r *http.Request) {
		for _, p := range photos {
			if p.id == r.URL.Query().Get("id") {
				reply(w, []map[string]any{{
					"imageWidth": p.imageWidth, "imageHeight": p.imageHeight,
					"boundingBoxX1": p.x1, "boundingBoxY1": p.y1, "boundingBoxX2": p.x2, "boundingBoxY2": p.y2,
				}})
				return
			}
		}
		reply(w, []any{})
	})
	mux.Handle("/", inner)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// A picture shot sideways goes in a tall slot and its focus is the face's
// center as fractions of the picture as shown, whether Immich's search says
// the size as shown or only the sensor's size with its orientation.
func TestASidewaysPhotoIsTallAndFocusesOnItsFace(t *testing.T) {
	t.Parallel()
	// The face box is 300 across and 360 down, at x 600 to 900 and y 2800 to 3160 of 3000 by 4000.
	face := sideways{
		x1: 600, y1: 2800, x2: 900, y2: 3160,
		wantX: 0.25, wantY: 0.745, wantWidth: 3000, wantHeight: 4000, wantShape: "tall",
		exifWidth: 4000, exifHeight: 3000, imageWidth: 3000, imageHeight: 4000,
	}
	asShown, onlyExif := face, face
	asShown.id, asShown.isTopLevel = "side-shown", true
	onlyExif.id = "side-exif"
	server := sidewaysStandIn(t, []sideways{asShown, onlyExif})
	env := immichEnv(t, server.URL, immich.APIKey)

	immichPost(t, env, "sync", http.StatusOK)
	got := photosAs(t, env.AsDevice(t))
	if got.State != "photos" || len(got.Photos) != 2 {
		t.Fatalf("the album: %s with %d photos", got.State, len(got.Photos))
	}
	for i, p := range got.Photos {
		if p.Shape != face.wantShape || p.Width != face.wantWidth || p.Height != face.wantHeight {
			t.Errorf("photo %d is %s %dx%d, want %s %dx%d", i, p.Shape, p.Width, p.Height, face.wantShape, face.wantWidth, face.wantHeight)
		}
		if p.FocusX == nil || p.FocusY == nil ||
			math.Abs(*p.FocusX-face.wantX) > 0.001 || math.Abs(*p.FocusY-face.wantY) > 0.001 {
			t.Errorf("photo %d focus %v %v, want %v %v", i, p.FocusX, p.FocusY, face.wantX, face.wantY)
		}
	}
}
