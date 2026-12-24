package idle_test

import (
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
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
	withFocus := 0
	for i, p := range got.Photos {
		if (p.FocusX == nil) != (p.FocusY == nil) {
			t.Fatalf("photo %d has one focus number only: %+v", i, p)
		}
		if p.FocusX == nil {
			continue
		}
		withFocus++
		if *p.FocusX < 0 || *p.FocusX > 1 || *p.FocusY < 0 || *p.FocusY > 1 {
			t.Errorf("photo %d focus out of range: %v %v", i, *p.FocusX, *p.FocusY)
		}
	}
	if withFocus != 6 {
		t.Fatalf("%d photos have a focus, want 6 (every third has no face)", withFocus)
	}
	// The mock puts the larger face of the first photo at 0.25, 0.35.
	if first := got.Photos[0]; first.FocusX == nil || math.Abs(*first.FocusX-0.25) > 0.01 || math.Abs(*first.FocusY-0.35) > 0.01 {
		t.Fatalf("first photo's focus: %+v", first)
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
