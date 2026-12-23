package idle_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const emptyAlbum = "5a1d3c0e-0000-4000-8000-00000000e0a2"

type listed = map[string]any

func standardAlbums() []listed {
	return []listed{
		{"id": dashboardAlbum, "albumName": "Dashboard", "assetCount": 9},
		{"id": emptyAlbum, "albumName": "Nothing yet", "assetCount": 0},
		{"id": weekendAlbum, "albumName": "Weekend away", "assetCount": 5},
	}
}

// liveImmich is the stand-in with an album list a test can change, and a
// search it can hold or fail per album.
type liveImmich struct {
	*httptest.Server
	mu     sync.Mutex
	albums []listed
	hold   map[string]chan struct{}
	fail   map[string]bool
}

func newLiveImmich(t *testing.T) *liveImmich {
	t.Helper()
	l := &liveImmich{albums: standardAlbums(), hold: map[string]chan struct{}{}, fail: map[string]bool{}}
	inner := quickHandler(t)
	l.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/albums" && r.Header.Get("X-Api-Key") == immich.APIKey:
			l.mu.Lock()
			body, _ := json.Marshal(l.albums)
			l.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
			return
		case r.Method == http.MethodPost && r.URL.Path == "/api/search/metadata":
			raw, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(raw))
			var in struct {
				Filter struct {
					AlbumIDs struct {
						Any []string `json:"any"`
					} `json:"albumIds"`
				} `json:"filter"`
			}
			_ = json.Unmarshal(raw, &in)
			id := ""
			if len(in.Filter.AlbumIDs.Any) > 0 {
				id = in.Filter.AlbumIDs.Any[0]
			}
			l.mu.Lock()
			gate, failing := l.hold[id], l.fail[id]
			l.mu.Unlock()
			if failing {
				http.Error(w, "down", http.StatusInternalServerError)
				return
			}
			if gate != nil {
				select {
				case <-gate:
				case <-r.Context().Done():
					return
				}
			}
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(l.Close)
	return l
}

func (l *liveImmich) setAlbums(albums []listed) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.albums = albums
}

func (l *liveImmich) holdSearch(id string) (release func()) {
	gate := make(chan struct{})
	l.mu.Lock()
	l.hold[id] = gate
	l.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { close(gate) }) }
}

func (l *liveImmich) failSearch(id string, on bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fail[id] = on
}

func putAlbum(t *testing.T, env *apitest.Env, address, album string) *http.Response {
	t.Helper()
	return apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/integrations/immich",
		wire.IntegrationInput{Settings: map[string]string{"url": address, "album": album}})
}

func syncAnyway(t *testing.T, env *apitest.Env) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/immich/sync", nil)
	_ = resp.Body.Close()
	return immichState(t, env)
}

// An upgrade leaves a wall with photos kept and only the old name. Its next
// sync finds the album by name and keeps its id, and no read of the wall, at
// any moment of it, finds anything but the photos.
func TestAnUpgradedWallNeverStopsDuringItsNextSync(t *testing.T) {
	t.Parallel()
	live := newLiveImmich(t)
	env := immichEnv(t, live.URL, immich.APIKey)
	wall := env.AsDevice(t)
	immichPost(t, env, "sync", http.StatusOK)

	var (
		wrong atomic.Int64
		reads atomic.Int64
		start = make(chan struct{})
		stop  = make(chan struct{})
		done  sync.WaitGroup
	)
	for range 3 {
		done.Add(1)
		go func() {
			defer done.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/idle/photos", nil)
				got := apitest.Decode[wire.IdlePhotos](t, resp)
				reads.Add(1)
				if got.State != "photos" || len(got.Photos) != 9 {
					wrong.Add(1)
				}
			}
		}()
	}
	close(start)
	for range 5 {
		immichPost(t, env, "sync", http.StatusOK)
	}
	close(stop)
	done.Wait()
	if reads.Load() == 0 || wrong.Load() != 0 {
		t.Fatalf("%d of %d reads were not the 9 photos", wrong.Load(), reads.Load())
	}
}

// What can go wrong with the wanted album, a name gone, an id gone, two with
// one name: the wall keeps playing what it has, and Admin says why.
func TestAWallKeepsItsPhotosAndSaysWhyWhenTheWantedAlbumCannotBeFound(t *testing.T) {
	t.Parallel()
	twins := func() []listed {
		return []listed{
			{"id": weekendAlbum, "albumName": "Dashboard", "assetCount": 5},
			{"id": dashboardAlbum, "albumName": "Dashboard", "assetCount": 9},
		}
	}
	for _, tc := range []struct {
		name   string
		pick   string
		albums []listed
		said   string
	}{
		{"the name is gone", "", []listed{{"id": emptyAlbum, "albumName": "Nothing yet"}}, "The album was not found in Immich. Pick one in Admin."},
		{"the id is gone", dashboardAlbum, []listed{{"id": weekendAlbum, "albumName": "Weekend away"}}, "The album was not found in Immich. Pick one in Admin."},
		{"two albums have the name", "", twins(), "Two albums are called Dashboard. Pick one in Admin."},
		{"two albums have the name in other cases", "", []listed{
			{"id": weekendAlbum, "albumName": "DASHBOARD"}, {"id": dashboardAlbum, "albumName": "dashboard"},
		}, "Two albums are called Dashboard. Pick one in Admin."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			live := newLiveImmich(t)
			env := immichEnv(t, live.URL, immich.APIKey)
			wall := env.AsDevice(t)
			immichPost(t, env, "sync", http.StatusOK)
			if tc.pick != "" {
				apitest.WantStatus(t, putAlbum(t, env, live.URL, tc.pick), http.StatusOK)
			}
			live.setAlbums(tc.albums)
			state := syncAnyway(t, env)
			if state.Failure != tc.said {
				t.Fatalf("said %q, want %q", state.Failure, tc.said)
			}
			// Still the first album, not the other of two, and not the samples.
			if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
				t.Fatalf("the wall has %s with %d photos", got.State, len(got.Photos))
			}
			if resp := apitest.Do(t, wall, http.MethodGet, photosAs(t, wall).Photos[0].URL, nil); resp.StatusCode != http.StatusOK {
				t.Fatalf("a kept photo is %d", resp.StatusCode)
			}
			// It is read again when the album is back, and the notice goes.
			live.setAlbums(standardAlbums())
			if state := immichPost(t, env, "sync", http.StatusOK); state.Failure != "" {
				t.Fatalf("after it came back: %+v", state)
			}
		})
	}
}

// A pick keeps the old photos on the wall until the new album has been read,
// then swaps in one step. Until then nothing is blank and nothing is mixed.
func TestAPickIsSwappedInOnlyOnceTheNewAlbumHasBeenRead(t *testing.T) {
	t.Parallel()
	live := newLiveImmich(t)
	env := immichEnv(t, live.URL, immich.APIKey)
	wall := env.AsDevice(t)
	immichPost(t, env, "sync", http.StatusOK)

	release := live.holdSearch(weekendAlbum)
	t.Cleanup(release)
	put := make(chan *http.Response, 1)
	go func() { put <- putAlbum(t, env, live.URL, weekendAlbum) }()
	// The new album is being read and is not there yet: the old one plays.
	for range 20 {
		if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
			t.Fatalf("while the pick is read: %s with %d photos", got.State, len(got.Photos))
		}
	}
	release()
	apitest.WantStatus(t, <-put, http.StatusOK)
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 5 {
		t.Fatalf("after the pick: %s with %d photos", got.State, len(got.Photos))
	}

	// A pick whose read fails changes nothing the wall plays, and says so.
	live.failSearch(dashboardAlbum, true)
	apitest.WantStatus(t, putAlbum(t, env, live.URL, dashboardAlbum), http.StatusOK)
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 5 {
		t.Fatalf("after a pick that could not be read: %s with %d photos", got.State, len(got.Photos))
	}
	if immichState(t, env).Failure == "" {
		t.Fatal("a failed read of the pick is not said")
	}
	live.failSearch(dashboardAlbum, false)
	immichPost(t, env, "sync", http.StatusOK)
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
		t.Fatalf("once it can be read: %s with %d photos", got.State, len(got.Photos))
	}
}

// Only one of the albums the key can see is stored; anything else is a 422
// with a sentence, and the stored pick and the photos stay as they were.
// Clearing the pick is allowed, and the wall keeps playing while the name is read.
func TestAPickThatIsNotAnAlbumTheKeySeesIsRefusedAndNothingChanges(t *testing.T) {
	t.Parallel()
	live := newLiveImmich(t)
	env := immichEnv(t, live.URL, immich.APIKey)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, putAlbum(t, env, live.URL, weekendAlbum), http.StatusOK)
	value := func() string {
		for _, f := range immichState(t, env).Fields {
			if f.Key == "album" {
				return f.Value
			}
		}
		return "?"
	}
	for _, bad := range []string{"gone", "5a1d3c0e-0000-4000-8000-0000000000ff", "../../etc", "a b", strings.Repeat("a", 65), "-leading"} {
		resp := putAlbum(t, env, live.URL, bad)
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if !strings.Contains(string(body), "That album is not in Immich. Pick one from the list.") {
			t.Errorf("%q: %s", bad, body)
		}
		if value() != weekendAlbum {
			t.Fatalf("%q changed the pick to %q", bad, value())
		}
		if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 5 {
			t.Fatalf("%q: the wall has %s with %d photos", bad, got.State, len(got.Photos))
		}
	}
	// The same pick again is not asked about; an address and a pick together are not taken.
	apitest.WantStatus(t, putAlbum(t, env, live.URL, weekendAlbum), http.StatusOK)
	// Clearing falls back to the name, which is read at once, and the wall never stops.
	apitest.WantStatus(t, putAlbum(t, env, live.URL, ""), http.StatusOK)
	if value() != "" {
		t.Fatalf("the pick is %q", value())
	}
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
		t.Fatalf("after clearing: %s with %d photos", got.State, len(got.Photos))
	}
}

// The wall's image route and the preview's both fetch through the key the
// server holds: a wrong key is an error that says nothing of it, and a good
// answer carries nosniff.
func TestImmichImageRoutesSendNosniffAndStayShutWithAWrongKey(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	good := immichEnv(t, standIn.URL, immich.APIKey)
	immichPost(t, good, "sync", http.StatusOK)
	wallPhoto := photosAs(t, good.AsDevice(t)).Photos[0].URL
	previewPhoto := apitest.Decode[wire.IdlePreview](t, apitest.Do(t, good.AsParent(t), http.MethodGet, albumsPath+"/"+dashboardAlbum+"/preview", nil)).Photos[0].URL
	for name, c := range map[string]*apitest.Client{"the wall's": good.AsDevice(t), "the preview's": good.AsParent(t)} {
		url := wallPhoto
		if name == "the preview's" {
			url = previewPhoto
		}
		resp := apitest.Do(t, c, http.MethodGet, url, nil)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s image: %d, nosniff %q", name, resp.StatusCode, resp.Header.Get("X-Content-Type-Options"))
		}
	}

	// The same server with a key Immich does not know, after photos were kept.
	const wrong = "a-key-nobody-gave-this-server"
	bad := immichEnv(t, standIn.URL, wrong)
	for name, c := range map[string]*apitest.Client{"the wall's": bad.AsDevice(t), "the preview's": bad.AsParent(t)} {
		url := "/api/v1/idle/photos/" + strings.TrimSuffix(strings.TrimPrefix(wallPhoto, "/api/v1/idle/photos/"), "/image") + "/image"
		if name == "the preview's" {
			url = previewPhoto
		}
		resp := apitest.Do(t, c, http.MethodGet, url, nil)
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK || bytes.Contains(body, []byte(wrong)) || bytes.Contains(body, []byte(immich.APIKey)) {
			t.Errorf("%s image with a wrong key: %d %s", name, resp.StatusCode, body)
		}
		if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s image error without nosniff", name)
		}
	}
}

// An album's name comes from outside: control and format characters go, it is
// cut to 200 characters, and a list beyond the bound read from Immich is cut
// before it is sorted.
func TestAnAlbumNameFromImmichIsCleanedAndCapped(t *testing.T) {
	t.Parallel()
	live := newLiveImmich(t)
	long := strings.Repeat("a", 300)
	albums := make([]listed, 0, 2602)
	albums = append(albums,
		listed{"id": "al-long", "albumName": long, "assetCount": 1},
		listed{"id": "al-dirty", "albumName": "  Sum\u202emer\x00\n trip\u200b  ", "assetCount": 1})
	for n := range 2600 {
		albums = append(albums, listed{"id": "al-" + strings.Repeat("x", n%30) + string(rune('a'+n%26)), "albumName": "Zz filler"})
	}
	live.setAlbums(albums)
	env := immichEnv(t, live.URL, immich.APIKey)
	got := albumsAs(t, env.AsParent(t))
	if len(got.Albums) != 200 || !got.More {
		t.Fatalf("%d albums, more %v", len(got.Albums), got.More)
	}
	names := map[string]bool{}
	for _, a := range got.Albums {
		names[a.Name] = true
		if utf8.RuneCountInString(a.Name) > 200 || strings.ContainsAny(a.Name, "\x00\n\u202e\u200b") || a.Name != strings.TrimSpace(a.Name) {
			t.Errorf("an unclean name: %q", a.Name)
		}
	}
	if !names[strings.Repeat("a", 200)] || !names["Summer trip"] {
		t.Errorf("cleaned names missing from %v", names)
	}
}
