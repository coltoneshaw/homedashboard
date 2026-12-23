package idle_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/idle"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// immichEnv is the whole server with the idle module reading Immich with
// key, the stand-in's address already given by a parent.
func immichEnv(t *testing.T, address, key string) *apitest.Env {
	t.Helper()
	env := moduletest.New(t, apitest.WithSecrets(map[string]map[string]string{idle.ImmichKey: {"API_KEY": key}}))
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+idle.ImmichKey,
		wire.IntegrationInput{Settings: map[string]string{"url": address}})
	apitest.WantStatus(t, set, http.StatusOK)
	return env
}

func immichState(t *testing.T, env *apitest.Env) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == idle.ImmichKey {
			return i
		}
	}
	t.Fatal("Immich is not among the integrations")
	return wire.Integration{}
}

// immichPost presses Check now or Sync now and answers with the integration
// as Admin shows it afterwards. A failure is an error status, and what it
// says is in Admin's state.
func immichPost(t *testing.T, env *apitest.Env, what string, want int) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+idle.ImmichKey+"/"+what, nil)
	apitest.WantStatus(t, resp, want)
	return immichState(t, env)
}

func setAlbum(t *testing.T, env *apitest.Env, name string) {
	t.Helper()
	set := wire.IdleSettings{Album: name, SlotSeconds: 10, BigSlotMinutes: 5, FadeSeconds: 2, Shuffle: true, DimPercent: 40}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/idle/settings", set), http.StatusOK)
}

// quickStandIn is the stand-in Immich with its pictures swapped for a tiny
// JPEG, drawn once here. The stand-in paints a real landscape when a picture
// is asked for, and under -race on a loaded box that can outlast the one
// outside call's ten seconds. A few pixels prove proxying, type, cap and
// etag as well as a landscape does. Albums and the key check are the
// stand-in's own.
func quickStandIn(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(quickHandler(t))
	t.Cleanup(server.Close)
	return server
}

// quickHandler is quickStandIn without the server, for a test that puts its
// own behavior in front of it.
func quickHandler(t *testing.T) http.Handler {
	t.Helper()
	var tiny bytes.Buffer
	if err := jpeg.Encode(&tiny, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	stub := immich.New(nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/assets/") && strings.HasSuffix(r.URL.Path, "/thumbnail") &&
			r.Header.Get("X-Api-Key") == immich.APIKey {
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(tiny.Bytes())
			return
		}
		stub.ServeHTTP(w, r)
	})
}

// Connect, sync, list, bytes, an album that is empty, one that is not there:
// the whole of Immich as the wall meets it, against the stand-in.
func TestTheWallReadsAnImmichAlbumFromTheStandIn(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.APIKey)
	wall := env.AsDevice(t)

	// Set up and proved by the save, but not read yet: the wall still has
	// the samples.
	if got := immichState(t, env); got.State != "connected" {
		t.Fatalf("after the address: %+v", got)
	}
	if got := photosAs(t, wall); got.State != "placeholder" {
		t.Fatalf("before a sync the wall has %q", got.State)
	}

	// The key is proved, then the album is read.
	if got := immichPost(t, env, "check", http.StatusOK); got.State != "connected" {
		t.Fatalf("after a check: %+v", got)
	}
	if got := immichPost(t, env, "sync", http.StatusOK); got.State != "connected" || got.Failure != "" {
		t.Fatalf("after a sync: %+v", got)
	}
	got := photosAs(t, wall)
	if got.State != "photos" || len(got.Photos) != 9 || got.Version == "" || got.Settings.Album != "Dashboard" {
		t.Fatalf("the album: %s with %d photos", got.State, len(got.Photos))
	}
	counts := map[string]int{}
	for _, p := range got.Photos {
		counts[p.Shape]++
		if p.Width <= 0 || p.Height <= 0 || len(p.Color) != 7 || !strings.HasSuffix(p.URL, "/image") {
			t.Errorf("a photo: %+v", p)
		}
	}
	if counts["wide"] != 3 || counts["tall"] != 3 || counts["square"] != 3 {
		t.Fatalf("shapes: %v", counts)
	}
	if again := photosAs(t, wall); again.Version != got.Version {
		t.Fatalf("the version moved with nothing changed")
	}

	// The bytes come through our route; the key and the address do not.
	resp := apitest.Do(t, wall, http.MethodGet, got.Photos[0].URL+"?size=small", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(body)); err != nil || resp.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("not a JPEG: %v, %q", err, resp.Header.Get("Content-Type"))
	}
	etag := resp.Header.Get("ETag")
	for name, values := range resp.Header {
		for _, v := range values {
			if strings.Contains(v, immich.APIKey) || strings.Contains(v, standIn.URL) {
				t.Errorf("header %s gave away the key or the address: %q", name, v)
			}
		}
	}
	if etag == "" {
		t.Fatal("no etag")
	}
	cond := apitest.Do(t, wall.With("If-None-Match", etag), http.MethodGet, got.Photos[0].URL+"?size=small", nil)
	apitest.WantStatus(t, cond, http.StatusNotModified)
	// A photo that is not in the album is not served, whatever Immich has.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/idle/photos/a55e7000-0000-4000-8000-000000000099/image", nil), http.StatusNotFound)

	// An album with nothing in it.
	setAlbum(t, env, "Nothing yet")
	if got := photosAs(t, wall); got.State != "empty" || len(got.Photos) != 0 || got.Settings.Album != "Nothing yet" {
		t.Fatalf("an empty album: %s with %d photos", got.State, len(got.Photos))
	}
	// An album that is not there: the wall keeps what it has (the empty
	// album it last read) and Admin says why, until a read of one succeeds.
	setAlbum(t, env, "No such album")
	if got := photosAs(t, wall); got.State != "empty" || len(got.Photos) != 0 {
		t.Fatalf("a missing album: %s with %d photos", got.State, len(got.Photos))
	}
	if got := immichState(t, env); got.Failure != "The album was not found in Immich. Pick one in Admin." {
		t.Fatalf("a missing album is said as %+v", got)
	}
	// And back: the name is matched without regard to case.
	setAlbum(t, env, "dashboard")
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
		t.Fatalf("the album again: %s with %d photos", got.State, len(got.Photos))
	}
}

// A key Immich turns away is a connection that has to be made again, said in
// the fixed words, with no key and no address in anything a screen is sent.
func TestARefusedImmichKeyNeedsConnectingAgain(t *testing.T) {
	t.Parallel()
	standIn := httptest.NewServer(immich.New(nil))
	t.Cleanup(standIn.Close)
	const wrongKey = "a-key-nobody-gave-this-server"
	env := immichEnv(t, standIn.URL, wrongKey)

	got := immichPost(t, env, "check", http.StatusBadGateway)
	if got.State != "failing" || got.Failure != "The key was not accepted. Check it, or type it again." {
		t.Fatalf("after a refused check: %+v", got)
	}
	if synced := immichPost(t, env, "sync", http.StatusBadGateway); synced.Failure != "The key was not accepted. Check it, or type it again." {
		t.Fatalf("after a refused sync: %+v", synced)
	}
	// Everything a parent or the wall is sent about it.
	var said []byte
	for _, c := range []*apitest.Client{env.AsParent(t), env.AsDevice(t)} {
		for _, path := range []string{"/api/v1/integrations/states", "/api/v1/idle/photos", "/api/v1/notices"} {
			resp := apitest.Do(t, c, http.MethodGet, path, nil)
			b, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			said = append(said, b...)
		}
	}
	// Admin shows the parent the address they typed in its own field, and
	// every sentence it has about the connection.
	said = append(said, []byte(got.Failure)...)
	said = append(said, []byte(immichState(t, env).Failure)...)
	if len(said) == 0 {
		t.Fatal("nothing was read")
	}
	for _, secret := range []string{wrongKey, immich.APIKey, standIn.URL, strings.TrimPrefix(standIn.URL, "http://")} {
		if bytes.Contains(said, []byte(secret)) {
			t.Errorf("a screen was sent %q", secret)
		}
	}
	// Still the samples: nothing was read.
	if got := photosAs(t, env.AsDevice(t)); got.State != "placeholder" {
		t.Fatalf("the wall has %q", got.State)
	}
}

// Immich 3.3.5 and 4.0.1 send an album without its photos and answer the
// search only for a key with asset.read. A key with the permissions the first
// version of the reader asked for (album.read and asset.view) is turned away
// by the search, and the wall keeps the samples.
func TestAnImmichKeyWithoutAssetReadCannotSyncTheAlbum(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.KeyWithoutAssetRead)

	if got := immichPost(t, env, "check", http.StatusOK); got.State != "connected" {
		t.Fatalf("the albums are readable with album.read: %+v", got)
	}
	if got := immichPost(t, env, "sync", http.StatusBadGateway); got.State != "failing" || got.Failure == "" {
		t.Fatalf("after a sync without asset.read: %+v", got)
	}
	if got := photosAs(t, env.AsDevice(t)); got.State != "placeholder" {
		t.Fatalf("the wall has %q", got.State)
	}
}

// A big album is read through the search a page of 250 at a time with the
// cursor Immich gave, and what is kept stops at 3000: the first 3000 in the
// order Immich sent, no error.
func TestAnImmichAlbumIsReadAPageAtATimeAndCapped(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		assets       int
		wantPhotos   int
		wantRequests int
		sameCursor   bool
	}{
		{"under a page", 40, 40, 1, false},
		{"three pages", 600, 600, 3, false},
		{"a full page near the body bound", 250, 250, 1, false},
		{"over the cap", 3500, 3000, 12, false},
		{"a cursor that never moves", 3500, 250, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Api-Key") != immich.APIKey {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/api/albums":
					_, _ = io.WriteString(w, `[{"id":"album-1","albumName":"Dashboard","assetCount":`+strconv.Itoa(tc.assets)+`}]`)
				case r.Method == http.MethodPost && r.URL.Path == "/api/search/metadata":
					requests.Add(1)
					var in struct {
						Filter struct {
							AlbumIDs struct {
								Any []string `json:"any"`
							} `json:"albumIds"`
						} `json:"filter"`
						Size   int    `json:"size"`
						Cursor string `json:"cursor"`
					}
					if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Size != 250 ||
						len(in.Filter.AlbumIDs.Any) != 1 || in.Filter.AlbumIDs.Any[0] != "album-1" {
						t.Errorf("a search: %+v, %v", in, err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					from := 0
					if in.Cursor != "" && in.Cursor != "stuck" {
						from, _ = strconv.Atoi(strings.TrimPrefix(in.Cursor, "from-"))
					}
					to := min(from+in.Size, tc.assets)
					items := make([]map[string]any, 0, to-from)
					for i := from; i < to; i++ {
						// An item as Immich sends it: exif of a few KB.
						items = append(items, map[string]any{
							"id": fmt.Sprintf("asset-%05d", i), "type": "IMAGE", "checksum": "c", "width": 400, "height": 300,
							"exifInfo": map[string]any{"make": "Camera", "description": strings.Repeat("d", 3000)},
						})
					}
					var next any
					if to < tc.assets {
						next = "from-" + strconv.Itoa(to)
					}
					if tc.sameCursor {
						next = "stuck"
					}
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{"assets": map[string]any{"items": items, "nextCursor": next}})
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)
			env := immichEnv(t, server.URL, immich.APIKey)

			if got := immichPost(t, env, "sync", http.StatusOK); got.State != "connected" || got.Failure != "" {
				t.Fatalf("after a sync: %+v", got)
			}
			got := photosAs(t, env.AsDevice(t))
			if got.State != "photos" || len(got.Photos) != tc.wantPhotos {
				t.Fatalf("the wall has %s with %d photos, want %d", got.State, len(got.Photos), tc.wantPhotos)
			}
			if first := got.Photos[0].ID; first != "asset-00000" {
				t.Errorf("the first photo is %q, not the first Immich sent", first)
			}
			if n := int(requests.Load()); n != tc.wantRequests {
				t.Errorf("%d searches, want %d", n, tc.wantRequests)
			}
		})
	}
}

// The key goes in a header, and a header goes where a redirect leads. A
// redirect to another host is not followed, so the key never leaves the
// address a parent typed.
func TestImmichNeverFollowsARedirectToAnotherHost(t *testing.T) {
	t.Parallel()
	var elsewhereAsked atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		elsewhereAsked.Add(1)
		if r.Header.Get("X-Api-Key") != "" {
			t.Error("the key was sent to the other host")
		}
		_ = json.NewEncoder(w).Encode([]any{})
	}))
	t.Cleanup(elsewhere.Close)
	// 127.0.0.1 and localhost are two hosts.
	away := strings.Replace(elsewhere.URL, "127.0.0.1", "localhost", 1)
	redirecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, away+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(redirecting.Close)

	env := immichEnv(t, redirecting.URL, "any-key")
	if got := immichPost(t, env, "check", http.StatusBadGateway); got.State != "failing" || got.Failure != "It did not answer." {
		t.Fatalf("after a redirect away: %+v", got)
	}
	if elsewhereAsked.Load() != 0 {
		t.Fatal("the redirect was followed")
	}
}

// What a parent types must be an http or https address, and nothing else is
// called.
func TestImmichRefusesAnAddressThatIsNotHTTP(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"file:///etc/passwd", "ftp://photos.local", "http://user:pass@photos.local", "photos.local:2283", "http://photos.local?x=1"} {
		t.Run(address, func(t *testing.T) {
			t.Parallel()
			env := immichEnv(t, address, "any-key")
			got := immichPost(t, env, "check", http.StatusConflict)
			if got.State == "connected" || strings.Contains(got.Failure, address) {
				t.Fatalf("an address of %q: %+v", address, got)
			}
		})
	}
}

// An Immich, or a proxy in front of it, can answer with a message that
// quotes the key it was sent. Whichever call fails, the key must not reach a
// log line, the call log, a notice or any response.
func TestImmichKeyIsInNoLogNoticeOrResponseWhenACallFails(t *testing.T) {
	t.Parallel()
	for _, failing := range []string{"/api/albums", "/api/search/", "/api/assets/"} {
		t.Run(failing, func(t *testing.T) {
			t.Parallel()
			var fail atomic.Bool
			stub := immich.New(nil)
			standIn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := r.URL.Path
				hit := path == failing || (strings.HasSuffix(failing, "/") && strings.HasPrefix(path, failing) && path != "/api/albums")
				if fail.Load() && hit {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = io.WriteString(w, `{"message":"bad key `+r.Header.Get("X-Api-Key")+`"}`)
					return
				}
				stub.ServeHTTP(w, r)
			}))
			t.Cleanup(standIn.Close)

			var logged apitest.LogBuffer
			log := slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
			env := moduletest.New(t, apitest.WithLog(log),
				apitest.WithSecrets(map[string]map[string]string{idle.ImmichKey: {"API_KEY": immich.APIKey}}))
			set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+idle.ImmichKey,
				wire.IntegrationInput{Settings: map[string]string{"url": standIn.URL}})
			apitest.WantStatus(t, set, http.StatusOK)
			immichPost(t, env, "sync", http.StatusOK)
			photos := photosAs(t, env.AsDevice(t))
			if len(photos.Photos) == 0 {
				t.Fatal("no photos to fetch")
			}

			fail.Store(true)
			var said []byte
			read := func(resp *http.Response) {
				b, _ := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				said = append(said, b...)
				for _, v := range resp.Header {
					said = append(said, []byte(strings.Join(v, " "))...)
				}
			}
			for _, what := range []string{"check", "sync"} {
				read(apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+idle.ImmichKey+"/"+what, nil))
			}
			read(apitest.Do(t, env.AsDevice(t), http.MethodGet, photos.Photos[0].URL, nil))
			for _, c := range []*apitest.Client{env.AsParent(t), env.AsDevice(t)} {
				for _, p := range []string{"/api/v1/integrations", "/api/v1/integrations/states", "/api/v1/idle/photos", "/api/v1/notices", "/api/v1/logs"} {
					read(apitest.Do(t, c, http.MethodGet, p, nil))
				}
			}
			if logged.Len() == 0 {
				t.Fatal("nothing was logged, so the test proves nothing")
			}
			said = append(said, logged.Bytes()...)
			if bytes.Contains(said, []byte(immich.APIKey)) {
				t.Errorf("the key reached a log line, notice or response")
			}
		})
	}
}

// A connected Immich whose sync found the album and kept no photo says so. A
// check alone never does, and an album with photos never does.
func TestTheHintForAnImmichAlbumWithNoPhotos(t *testing.T) {
	t.Parallel()
	const hint = "Connected. That album has no photos."
	cases := []struct {
		name   string
		album  string
		synced bool
		want   string
	}{
		{"checked only", "", false, ""},
		{"synced, album with photos", "Dashboard", true, ""},
		{"synced, empty album", "Nothing yet", true, hint},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			standIn := quickStandIn(t)
			env := immichEnv(t, standIn.URL, immich.APIKey)
			if tc.synced {
				setAlbum(t, env, tc.album)
				immichPost(t, env, "sync", http.StatusOK)
			}
			if got := immichState(t, env); got.State != "connected" || got.SetupHint != tc.want {
				t.Fatalf("state %q hint %q, want %q", got.State, got.SetupHint, tc.want)
			}
		})
	}
}
