package idle_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	albumsPath = "/api/v1/integrations/immich/albums"
	// The stand-in's ids, as its albums list sends them.
	dashboardAlbum = "5a1d3c0e-0000-4000-8000-00000000d0a1"
	weekendAlbum   = "5a1d3c0e-0000-4000-8000-00000000c0a3"
)

func albumsAs(t *testing.T, c *apitest.Client) wire.IdleAlbums {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, albumsPath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.IdleAlbums](t, resp)
}

func previewAs(t *testing.T, c *apitest.Client, id string) wire.IdlePreview {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, albumsPath+"/"+id+"/preview", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.IdlePreview](t, resp)
}

// Only a parent is shown what the key can see in Immich.
func TestOnlyAParentMayListOrPreviewAlbums(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.APIKey)
	for _, tc := range []struct {
		who    string
		client *apitest.Client
		want   int
	}{
		{"a parent", env.AsParent(t), http.StatusOK},
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID), http.StatusForbidden},
		{"the bare wall", env.AsDevice(t), http.StatusForbidden},
	} {
		for _, path := range []string{albumsPath, albumsPath + "/" + dashboardAlbum + "/preview"} {
			t.Run(tc.who+" "+path, func(t *testing.T) {
				resp := apitest.Do(t, tc.client, http.MethodGet, path, nil)
				apitest.WantStatus(t, resp, tc.want)
				_ = resp.Body.Close()
			})
		}
	}
}

func TestTheAlbumListIsSortedAndSaysWhatIsWrong(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	ok := immichEnv(t, standIn.URL, immich.APIKey)
	got := albumsAs(t, ok.AsParent(t))
	names := make([]string, 0, len(got.Albums))
	for _, a := range got.Albums {
		names = append(names, fmt.Sprintf("%s:%d", a.Name, a.Count))
	}
	if got.State != "connected" || got.More || !slices.Equal(names, []string{"Dashboard:9", "Nothing yet:0", "Weekend away:5"}) {
		t.Fatalf("the list: %+v %v", got, names)
	}
	if got.Albums[2].UpdatedAt == nil {
		t.Error("the stand-in sends a time for the weekend album")
	}

	for _, tc := range []struct {
		name, key, state, missing string
	}{
		{"a wrong key", "a-key-nobody-gave-this-server", "wrong_key", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := immichEnv(t, standIn.URL, tc.key)
			got := albumsAs(t, env.AsParent(t))
			if got.State != tc.state || got.Missing != tc.missing || len(got.Albums) != 0 {
				t.Fatalf("got %+v", got)
			}
			raw, _ := json.Marshal(got)
			for _, secret := range []string{tc.key, standIn.URL, "statusCode"} {
				if bytes.Contains(raw, []byte(secret)) {
					t.Errorf("the answer carries %q", secret)
				}
			}
		})
	}

	// Not set up: no address given at all.
	t.Run("not set up", func(t *testing.T) {
		env := immichEnvWithoutAddress(t)
		if got := albumsAs(t, env.AsParent(t)); got.State != "not_set_up" {
			t.Fatalf("got %+v", got)
		}
	})
}

// A key that lacks asset.read can list albums but not look inside one; the
// answer names the permission and nothing else.
func TestAPreviewNamesAMissingPermission(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.KeyWithoutAssetRead)
	got := previewAs(t, env.AsParent(t), dashboardAlbum)
	if got.State != "missing_permission" || got.Missing != "asset.read" || len(got.Photos) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestAPreviewShowsUpToSixPhotosOfAnyAlbumAndKeepsNothing(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.APIKey)
	parent := env.AsParent(t)
	for _, tc := range []struct {
		name, id string
		photos   int
		tall     int
	}{
		{"a long album is cut to six", dashboardAlbum, 6, -1},
		{"a short one is whole, and mostly portrait", weekendAlbum, 5, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := previewAs(t, parent, tc.id)
			if got.State != "connected" || len(got.Photos) != tc.photos {
				t.Fatalf("got %+v", got)
			}
			tall := 0
			for _, p := range got.Photos {
				if p.Shape == "tall" {
					tall++
				}
				if !strings.HasPrefix(p.URL, albumsPath+"/"+tc.id+"/preview/photos/") || !strings.HasSuffix(p.URL, "/image") {
					t.Errorf("a url: %q", p.URL)
				}
			}
			if tc.tall >= 0 && tall != tc.tall {
				t.Errorf("%d portrait photos, want %d", tall, tc.tall)
			}
			// The bytes come through us.
			resp := apitest.Do(t, parent, http.MethodGet, got.Photos[0].URL, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if _, err := jpeg.Decode(bytes.NewReader(body)); err != nil {
				t.Fatalf("not a JPEG: %v", err)
			}
			if resp.Header.Get("ETag") == "" {
				t.Error("no etag")
			}
		})
	}
	// Nothing was chosen or kept: the wall still has the samples.
	if got := photosAs(t, env.AsDevice(t)); got.State != "placeholder" {
		t.Fatalf("the wall has %q", got.State)
	}
	// The wall cannot use the preview's route.
	first := previewAs(t, parent, weekendAlbum).Photos[0]
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, first.URL, nil)
	apitest.WantStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
}

func TestAPreviewServesNoPhotoButItsOwnAndKnowsNoAlbumItWasNotGiven(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.APIKey)
	parent := env.AsParent(t)
	dashboard := previewAs(t, parent, dashboardAlbum)
	weekend := previewAs(t, parent, weekendAlbum)
	// A photo of the weekend album that is not among Dashboard's six.
	inWeekend := ""
	for _, p := range weekend.Photos {
		if !slices.ContainsFunc(dashboard.Photos, func(d wire.IdlePhoto) bool { return d.ID == p.ID }) {
			inWeekend = p.ID
		}
	}
	if inWeekend == "" {
		t.Fatal("the albums share every photo: nothing to test with")
	}
	// Dashboard's photo 7 and 8 are in the album but past the six shown.
	sixth := previewAs(t, parent, dashboardAlbum).Photos[5].ID
	for _, tc := range []struct {
		name, path string
		want       int
	}{
		{"its own photo", albumsPath + "/" + dashboardAlbum + "/preview/photos/" + dashboard.Photos[0].ID + "/image", http.StatusOK},
		{"another album's photo", albumsPath + "/" + dashboardAlbum + "/preview/photos/" + inWeekend + "/image", http.StatusNotFound},
		{"an asset of nobody's album", albumsPath + "/" + dashboardAlbum + "/preview/photos/a55e7000-0000-4000-8000-000000000099/image", http.StatusNotFound},
		{"the sixth is still in", albumsPath + "/" + dashboardAlbum + "/preview/photos/" + sixth + "/image", http.StatusOK},
		{"an unknown album", albumsPath + "/5a1d3c0e-0000-4000-8000-0000000000ff/preview", http.StatusNotFound},
		{"an id that is no id", albumsPath + "/..%2F..%2Fx/preview", http.StatusNotFound},
		{"a photo of an unknown album", albumsPath + "/5a1d3c0e-0000-4000-8000-0000000000ff/preview/photos/" + inWeekend + "/image", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodGet, tc.path, nil)
			_ = resp.Body.Close()
			if resp.StatusCode != tc.want && (tc.want != http.StatusNotFound || resp.StatusCode != http.StatusUnprocessableEntity) {
				t.Fatalf("status %d, want %d", resp.StatusCode, tc.want)
			}
		})
	}
}

// More albums than the picker lists are cut after sorting, and the answer says so.
func TestTheAlbumListIsCapped(t *testing.T) {
	t.Parallel()
	many := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != immich.APIKey || r.URL.Path != "/api/albums" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		var out []map[string]any
		for n := 250; n > 0; n-- {
			out = append(out, map[string]any{"id": fmt.Sprintf("al-%03d", n), "albumName": fmt.Sprintf("Album %03d", n), "assetCount": n})
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(many.Close)
	env := immichEnv(t, many.URL, immich.APIKey)
	got := albumsAs(t, env.AsParent(t))
	if len(got.Albums) != 200 || !got.More || got.Albums[0].Name != "Album 001" || got.Albums[199].Name != "Album 200" {
		t.Fatalf("%d albums, more %v, first %q", len(got.Albums), got.More, got.Albums[0].Name)
	}
}

// A wall set up before an album could be picked has only the name. It keeps
// playing after the upgrade with no step from anyone, Admin says which album it
// is, and picking one by id moves the wall to it.
func TestAWallThatKnowsOnlyTheAlbumNameKeepsPlayingAndCanBePicked(t *testing.T) {
	t.Parallel()
	standIn := quickStandIn(t)
	env := immichEnv(t, standIn.URL, immich.APIKey)
	wall := env.AsDevice(t)
	immichPost(t, env, "sync", http.StatusOK)
	if got := photosAs(t, wall); got.State != "photos" || len(got.Photos) != 9 {
		t.Fatalf("by name: %s with %d", got.State, len(got.Photos))
	}
	field := func() wire.IntegrationField {
		for _, f := range immichState(t, env).Fields {
			if f.Key == "album" {
				return f
			}
		}
		t.Fatal("no album field")
		return wire.IntegrationField{}
	}
	if f := field(); f.Value != "" || f.ValueName != "Dashboard" || f.ValueCount == nil || *f.ValueCount != 9 {
		t.Fatalf("what Admin says before a pick: %+v", f)
	}

	// Pick the other album, with the address kept as it is (no PIN: the album is not an address).
	// The platform reads it at once, and the wall moves to it in one step.
	put := apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/integrations/immich",
		wire.IntegrationInput{Settings: map[string]string{"url": standIn.URL, "album": weekendAlbum}})
	apitest.WantStatus(t, put, http.StatusOK)
	got := photosAs(t, wall)
	if got.State != "photos" || len(got.Photos) != 5 {
		t.Fatalf("after the pick: %s with %d", got.State, len(got.Photos))
	}
	if f := field(); f.Value != weekendAlbum || f.ValueName != "Weekend away" || f.ValueCount == nil || *f.ValueCount != 5 {
		t.Fatalf("what Admin says after: %+v", f)
	}
}

// immichEnvWithoutAddress has the key but no address, as a fresh install does.
func immichEnvWithoutAddress(t *testing.T) *apitest.Env {
	t.Helper()
	return moduletest.New(t, apitest.WithSecrets(map[string]map[string]string{"immich": {"API_KEY": immich.APIKey}}))
}

// An album is checked with the address and key kept now, so it cannot be
// saved in one request with a new address or a new key: refused alike, with
// the same sentence, and nothing in the request is stored.
func TestAnAlbumIsNotSavedInTheSameWriteAsAnAddressOrAKey(t *testing.T) {
	t.Parallel()
	const sentence = "Save the address first, then choose album."
	cases := []struct {
		name     string
		settings func(address string) map[string]string
		secrets  map[string]string
	}{
		{"with a new address", func(string) map[string]string {
			return map[string]string{"url": "http://elsewhere.example", "album": weekendAlbum}
		}, nil},
		{"with a key", func(address string) map[string]string {
			return map[string]string{"url": address, "album": weekendAlbum}
		}, map[string]string{"API_KEY": immich.APIKey}},
		{"with a new address and a key", func(string) map[string]string {
			return map[string]string{"url": "http://elsewhere.example", "album": weekendAlbum}
		}, map[string]string{"API_KEY": "another-key-value"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			standIn := quickStandIn(t)
			// The key is typed, not in the environment, so a key can be sent.
			env := moduletest.New(t, apitest.WithSealKey(apitest.SealKey))
			pinned := env.AsParentWithPIN(t)
			first := apitest.Do(t, pinned, http.MethodPut, "/api/v1/integrations/immich", wire.IntegrationInput{
				Settings: map[string]string{"url": standIn.URL}, Secrets: map[string]string{"API_KEY": immich.APIKey},
			})
			apitest.WantStatus(t, first, http.StatusOK)
			put := apitest.Do(t, pinned, http.MethodPut, "/api/v1/integrations/immich", wire.IntegrationInput{
				Settings: tc.settings(standIn.URL), Secrets: tc.secrets,
			})
			apitest.WantStatus(t, put, http.StatusUnprocessableEntity)
			raw, _ := io.ReadAll(put.Body)
			_ = put.Body.Close()
			if !strings.Contains(string(raw), sentence) {
				t.Fatalf("answer: %s", raw)
			}
			got := immichState(t, env)
			for _, f := range got.Fields {
				if f.Key == "url" && f.Value != standIn.URL || f.Key == "album" && f.Value != "" {
					t.Errorf("a field changed: %+v", f)
				}
			}
			if strings.Contains(string(raw), "another-key-value") {
				t.Error("the key is in the answer")
			}
		})
	}
}
