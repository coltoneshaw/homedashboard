package idle_test

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// facesStandIn is the quick stand-in with a count of the face questions asked.
func facesStandIn(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var asked atomic.Int32
	inner := quickHandler(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/faces" {
			asked.Add(1)
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server, &asked
}

// A key with face.read gives each photo the center of its largest face, once
// per checksum: a second sync asks nothing. A photo without a face has none.
func TestImmichPhotosFocusOnTheLargestFaceAndAreAskedOnce(t *testing.T) {
	t.Parallel()
	server, asked := facesStandIn(t)
	env := immichEnv(t, server.URL, immich.APIKey)
	wall := env.AsDevice(t)

	immichPost(t, env, "sync", http.StatusOK)
	if got := asked.Load(); got != 9 {
		t.Fatalf("faces asked for %d photos, want 9", got)
	}
	got := photosAs(t, wall)
	for i, p := range got.Photos {
		// The stand-in's asset ids end in the sample's number plus one.
		n, err := strconv.Atoi(p.ID[len(p.ID)-12:])
		if err != nil {
			t.Fatalf("photo id %q: %v", p.ID, err)
		}
		n--
		if (p.FocusX == nil) != (p.FocusY == nil) {
			t.Fatalf("photo %d has one focus number only: %+v", i, p)
		}
		if n%3 == 2 {
			if p.FocusX != nil {
				t.Errorf("photo %d has no face but a focus: %+v", i, p)
			}
			continue
		}
		// The stand-in puts the larger of its two faces at this center.
		wantX, wantY := 0.25+0.05*float64(n%5), 0.35+0.05*float64(n%4)
		if p.FocusX == nil || math.Abs(*p.FocusX-wantX) > 0.01 || math.Abs(*p.FocusY-wantY) > 0.01 {
			t.Errorf("photo %d focus: %+v, want %v %v", i, p, wantX, wantY)
		}
	}

	immichPost(t, env, "sync", http.StatusOK)
	if got := asked.Load(); got != 9 {
		t.Fatalf("a second sync asked again: %d questions in all", got)
	}
}

// A key without face.read changes nothing: the sync works, the photos have no
// focus, and Immich is asked once, not once a photo.
func TestImmichKeyWithoutFaceReadSyncsWithNoFocus(t *testing.T) {
	t.Parallel()
	server, asked := facesStandIn(t)
	env := immichEnv(t, server.URL, immich.KeyWithoutFaceRead)

	if got := immichPost(t, env, "sync", http.StatusOK); got.State != "connected" || got.Failure != "" {
		t.Fatalf("after a sync: %+v", got)
	}
	if got := asked.Load(); got != 1 {
		t.Fatalf("faces asked %d times, want 1", got)
	}
	got := photosAs(t, env.AsDevice(t))
	if got.State != "photos" || len(got.Photos) != 9 {
		t.Fatalf("the album: %s with %d photos", got.State, len(got.Photos))
	}
	for i, p := range got.Photos {
		if p.FocusX != nil || p.FocusY != nil {
			t.Errorf("photo %d has a focus: %+v", i, p)
		}
	}
}

// The faces are asked after the photos are kept, a hundred at most in a run:
// a big album is saved whole at once, and the rest are asked at the next sync.
func TestImmichFacesAreAskedAfterThePhotosAHundredAtATime(t *testing.T) {
	t.Parallel()
	const assets = 250
	var asked atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/albums":
			_, _ = io.WriteString(w, `[{"id":"album-1","albumName":"Dashboard","assetCount":250}]`)
		case r.URL.Path == "/api/search/metadata":
			items := make([]map[string]any, 0, assets)
			for i := range assets {
				items = append(items, map[string]any{"id": fmt.Sprintf("asset-%05d", i), "type": "IMAGE", "checksum": "c", "width": 400, "height": 300})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"assets": map[string]any{"items": items, "nextCursor": nil}})
		case r.URL.Path == "/api/faces":
			asked.Add(1)
			_, _ = io.WriteString(w, `[]`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	env := immichEnv(t, server.URL, immich.APIKey)

	for i, want := range []int32{100, 200, 250, 250} {
		if got := immichPost(t, env, "sync", http.StatusOK); got.State != "connected" || got.Failure != "" {
			t.Fatalf("sync %d: %+v", i+1, got)
		}
		if got := photosAs(t, env.AsDevice(t)); len(got.Photos) != assets {
			t.Fatalf("sync %d: the wall has %d photos, want all %d", i+1, len(got.Photos), assets)
		}
		if got := asked.Load(); got != want {
			t.Fatalf("after sync %d faces were asked for %d photos, want %d", i+1, got, want)
		}
	}
}

// A key without face.read is told so in the log once, not at every sync, and
// no notice is raised: the permission is optional.
func TestImmichRefusedFacesAreLoggedOnceAndRaiseNoNotice(t *testing.T) {
	t.Parallel()
	server, _ := facesStandIn(t)
	env := immichEnv(t, server.URL, immich.KeyWithoutFaceRead)
	for range 3 {
		immichPost(t, env, "sync", http.StatusOK)
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug&limit=200", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	said := 0
	for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
		if e.Message == "Immich did not give faces" {
			said++
		}
	}
	if said != 1 {
		t.Fatalf("the refusal was logged %d times in three syncs, want 1", said)
	}
	notices := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil))
	for _, n := range notices.Notices {
		if strings.Contains(strings.ToLower(n.Type+n.Subject), "face") {
			t.Errorf("a notice about faces: %+v", n)
		}
	}
}
