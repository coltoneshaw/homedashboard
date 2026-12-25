package idle_test

import (
	"bytes"
	"image/jpeg"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func photosAs(t *testing.T, c *apitest.Client) wire.IdlePhotos {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/idle/photos", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.IdlePhotos](t, resp)
}

// The bare wall, nobody signed in, is who the idle screen is drawn for: it
// is sent the sample set until a photo service is connected.
func TestTheBareWallIsSentTheSamplePhotos(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	got := photosAs(t, env.AsDevice(t))
	if got.State != "placeholder" || len(got.Photos) != 24 || got.Version == "" {
		t.Fatalf("the answer: %s with %d photos, version %q", got.State, len(got.Photos), got.Version)
	}
	// The wall's mix, each photo in the shape its own size says.
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, p := range got.Photos {
		counts[p.Shape]++
		want := "square"
		switch {
		case p.Width*10 > p.Height*12:
			want = "wide"
		case p.Height*10 > p.Width*12:
			want = "tall"
		}
		if p.Shape != want || seen[p.ID] || p.URL != "/api/v1/idle/photos/"+p.ID+"/image" || len(p.Color) != 7 {
			t.Errorf("a photo: %+v", p)
		}
		seen[p.ID] = true
	}
	if counts["wide"] != 9 || counts["tall"] != 6 || counts["square"] != 9 {
		t.Fatalf("shapes: %v", counts)
	}
	want := wire.IdleSettings{Album: "Dashboard", SlotSeconds: 10, BigSlotMinutes: 5, FadeSeconds: 2, Shuffle: true, DimPercent: 40}
	if got.Settings != want {
		t.Fatalf("settings: %+v", got.Settings)
	}
	if again := photosAs(t, env.AsDevice(t)); again.Version != got.Version {
		t.Fatalf("the version moved with nothing changed: %s then %s", got.Version, again.Version)
	}
	// Nobody at all is not the wall.
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/idle/photos", nil), http.StatusUnauthorized)
}

func TestTheImageComesWithCacheHeadersAndAnEtag(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	for _, c := range []struct {
		name         string
		path         string
		w, h         int
		contentFound bool
	}{
		{"wide at the default size", "/api/v1/idle/photos/sample-01/image", 1280, 800, true},
		{"wide small", "/api/v1/idle/photos/sample-01/image?size=small", 480, 300, true},
		{"tall small", "/api/v1/idle/photos/sample-03/image?size=small", 300, 480, true},
		{"square medium", "/api/v1/idle/photos/sample-02/image?size=medium", 1280, 1280, true},
		{"wide large is the original", "/api/v1/idle/photos/sample-01/image?size=large", 2400, 1500, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, wall, http.MethodGet, c.path, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := resp.Header.Get("Content-Type"); got != "image/jpeg" {
				t.Errorf("content type %q", got)
			}
			if got := resp.Header.Get("Cache-Control"); got != "private, max-age=3600" {
				t.Errorf("cache control %q", got)
			}
			etag := resp.Header.Get("ETag")
			if len(etag) < 10 || !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
				t.Errorf("etag %q", etag)
			}
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			img, err := jpeg.Decode(bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			if b := img.Bounds(); b.Dx() != c.w || b.Dy() != c.h {
				t.Errorf("drawn %d x %d, want %d x %d", b.Dx(), b.Dy(), c.w, c.h)
			}
		})
	}
}

func TestAConditionalRequestIsAnswered304(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	const path = "/api/v1/idle/photos/sample-04/image?size=small"
	first := apitest.Do(t, wall, http.MethodGet, path, nil)
	apitest.WantStatus(t, first, http.StatusOK)
	etag := first.Header.Get("ETag")
	// A different size is different bytes, so another etag.
	other := apitest.Do(t, wall, http.MethodGet, "/api/v1/idle/photos/sample-04/image?size=medium", nil)
	if other.Header.Get("ETag") == etag {
		t.Fatal("two sizes have one etag")
	}
	for _, c := range []struct {
		name   string
		header string
		want   int
	}{
		{"the same etag", etag, http.StatusNotModified},
		{"a weak copy of it", "W/" + etag, http.StatusNotModified},
		{"one of a list", `"other", ` + etag, http.StatusNotModified},
		{"any", "*", http.StatusNotModified},
		{"another etag", `"stale"`, http.StatusOK},
		{"another size's etag", other.Header.Get("ETag"), http.StatusOK},
		{"nothing", "", http.StatusOK},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			client := wall
			if c.header != "" {
				client = wall.With("If-None-Match", c.header)
			}
			resp := apitest.Do(t, client, http.MethodGet, path, nil)
			apitest.WantStatus(t, resp, c.want)
			body, _ := io.ReadAll(resp.Body)
			if (c.want == http.StatusNotModified) != (len(body) == 0) {
				t.Errorf("%d bytes with status %d", len(body), c.want)
			}
			if resp.Header.Get("ETag") != etag || resp.Header.Get("Cache-Control") != "private, max-age=3600" {
				t.Errorf("headers: %v", resp.Header)
			}
		})
	}
}

func TestTheImageRouteRefusesWhatIsNotAPhoto(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	for _, c := range []struct {
		name string
		path string
		want int
	}{
		{"an id the album does not have", "/api/v1/idle/photos/sample-99/image", http.StatusNotFound},
		{"an id from another album", "/api/v1/idle/photos/0f4e7a3c-1111-2222-3333-444455556666/image", http.StatusNotFound},
		{"an id that is not an id", "/api/v1/idle/photos/..%2Fsecret/image", http.StatusUnprocessableEntity},
		{"a size that is not offered", "/api/v1/idle/photos/sample-01/image?size=huge", http.StatusUnprocessableEntity},
		{"a size of numbers", "/api/v1/idle/photos/sample-01/image?size=5000", http.StatusUnprocessableEntity},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, c.path, nil), c.want)
		})
	}
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/idle/photos/sample-01/image", nil), http.StatusUnauthorized)
}

// A parent hides the photos, or the album, in Admin. The wall and a child
// are then told there is no album, and the bytes are not served; a parent
// is always sent them.
func TestAParentCanHideThePhotosOrTheAlbum(t *testing.T) {
	t.Parallel()
	const image = "/api/v1/idle/photos/sample-01/image"
	for _, c := range []struct {
		name string
		// rules are put in order: thing, who.
		rules  []wire.VisibilityInput
		things []string
		// wall, fi and wren are whether each still sees the photos.
		wall, fi, wren bool
	}{
		{name: "the source to parents", things: []string{"idle.photos"}, rules: []wire.VisibilityInput{{Audience: "parents"}}},
		{name: "the album to parents", things: []string{"idle.album.placeholder"}, rules: []wire.VisibilityInput{{Audience: "parents"}}},
		{name: "the album to Fi", things: []string{"idle.album.placeholder"}, rules: []wire.VisibilityInput{{Audience: "people"}}, fi: true},
		// The nearer rule wins, as everywhere: the album's own says everyone.
		{
			name: "the album to everyone, in a source for parents", things: []string{"idle.photos", "idle.album.placeholder"},
			rules: []wire.VisibilityInput{{Audience: "parents"}, {Audience: "everyone"}}, wall: true, fi: true, wren: true,
		},
		{name: "no rule", wall: true, fi: true, wren: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
			// Listed for the parents, the album under the source, both open.
			listed := apitest.Decode[wire.Visibility](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil))
			if !slices.ContainsFunc(listed.Things, func(th wire.VisibleThing) bool {
				return th.ID == "idle.album.placeholder" && th.Parent == "idle.photos" && th.Module == "idle" && th.IsOpen
			}) || !slices.ContainsFunc(listed.Things, func(th wire.VisibleThing) bool { return th.ID == "idle.photos" && th.IsOpen }) {
				t.Fatalf("the things are not listed: %+v", listed.Things)
			}
			for i, thing := range c.things {
				rule := c.rules[i]
				if rule.Audience == "people" {
					rule.PersonIDs = []int64{fi}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing, rule), http.StatusOK)
			}
			for who, seen := range map[string]struct {
				client *apitest.Client
				sees   bool
			}{
				"the bare wall": {env.AsDevice(t), c.wall},
				"Fi":            {env.AsPerson(t, fi), c.fi},
				"Wren":          {env.AsPerson(t, wren), c.wren},
			} {
				got := photosAs(t, seen.client)
				if seen.sees && (got.State != "placeholder" || len(got.Photos) != 24) {
					t.Errorf("%s: %s with %d photos, want the sample set", who, got.State, len(got.Photos))
				}
				if !seen.sees && (got.State != "notFound" || got.Photos == nil || len(got.Photos) != 0) {
					t.Errorf("%s: %s with %v, want notFound and an empty list", who, got.State, got.Photos)
				}
				want := http.StatusNotFound
				if seen.sees {
					want = http.StatusOK
				}
				resp := apitest.Do(t, seen.client, http.MethodGet, image, nil)
				if resp.StatusCode != want {
					t.Errorf("%s: the bytes answered %d, want %d", who, resp.StatusCode, want)
				}
				// A cached copy is no way round it: the etag is no key either.
				if !seen.sees {
					tagged := apitest.Do(t, seen.client.With("If-None-Match", "*"), http.MethodGet, image, nil)
					if tagged.StatusCode != http.StatusNotFound {
						t.Errorf("%s: a conditional request answered %d", who, tagged.StatusCode)
					}
				}
			}
			if got := photosAs(t, env.AsParent(t)); got.State != "placeholder" || len(got.Photos) != 24 {
				t.Errorf("a parent: %s with %d photos", got.State, len(got.Photos))
			}
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, image, nil), http.StatusOK)
		})
	}
}

func TestTheSettings(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	events := env.Published(t)
	wall := env.AsDevice(t)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	good := wire.IdleSettings{Album: "Family", SlotSeconds: 20, BigSlotMinutes: 10, FadeSeconds: 0, Shuffle: false, DimPercent: 55}

	// Nothing saved yet reads as the defaults, photos dimmed to 40 percent.
	if got := photosAs(t, wall).Settings; got.DimPercent != 40 {
		t.Fatalf("default dim: %+v", got)
	}
	// Only a parent changes them.
	for _, c := range []*apitest.Client{wall, kid} {
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, "/api/v1/idle/settings", good), http.StatusForbidden)
	}
	// Each out-of-range value is refused, and nothing is kept.
	for _, c := range []struct {
		name string
		edit func(*wire.IdleSettings)
	}{
		{"no album", func(s *wire.IdleSettings) { s.Album = "" }},
		{"an album name of only spaces", func(s *wire.IdleSettings) { s.Album = "   " }},
		{"an album name that is too long", func(s *wire.IdleSettings) { s.Album = strings.Repeat("a", 81) }},
		{"a slot faster than 5 seconds", func(s *wire.IdleSettings) { s.SlotSeconds = 4 }},
		{"a slot slower than 300 seconds", func(s *wire.IdleSettings) { s.SlotSeconds = 301 }},
		{"a big slot under a minute", func(s *wire.IdleSettings) { s.BigSlotMinutes = 0 }},
		{"a big slot over an hour", func(s *wire.IdleSettings) { s.BigSlotMinutes = 61 }},
		{"a fade under 0", func(s *wire.IdleSettings) { s.FadeSeconds = -1 }},
		{"a fade over 10", func(s *wire.IdleSettings) { s.FadeSeconds = 11 }},
		{"a dim under 10 percent", func(s *wire.IdleSettings) { s.DimPercent = 9 }},
		{"a dim over 100 percent", func(s *wire.IdleSettings) { s.DimPercent = 101 }},
	} {
		t.Run(c.name, func(t *testing.T) {
			bad := good
			c.edit(&bad)
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/idle/settings", bad), http.StatusUnprocessableEntity)
		})
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("events after refused writes: %v", got)
	}

	resp := apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/idle/settings", good)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.IdleSettings](t, resp); got != good {
		t.Fatalf("as saved: %+v", got)
	}
	if got := events(); !slices.Equal(got, []string{"idle.settings.updated: idle"}) {
		t.Fatalf("events: %v", got)
	}
	// The wall reads them in its photos answer and on their own.
	if got := photosAs(t, wall).Settings; got != good {
		t.Fatalf("in the photos: %+v", got)
	}
	read := apitest.Do(t, wall, http.MethodGet, "/api/v1/idle/settings", nil)
	apitest.WantStatus(t, read, http.StatusOK)
	if got := apitest.Decode[wire.IdleSettings](t, read); got != good {
		t.Fatalf("read back: %+v", got)
	}
}

// The album's name is the thing a parent can hide, so a reader who may not
// see the album is not sent its name with the settings, on the photos answer
// or on its own. The pace and the dimming are everyone's.
func TestTheSettingsLeaveOutAnAlbumTheReaderMayNotSee(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		rule  wire.VisibilityInput
		thing string
		// who is whether each reader is sent the album's name.
		parent, fi, wren, wall, readToken, writeToken bool
	}{
		{"the album to parents", wire.VisibilityInput{Audience: "parents"}, "idle.album.placeholder", true, false, false, false, false, false},
		{"the source to parents", wire.VisibilityInput{Audience: "parents"}, "idle.photos", true, false, false, false, false, false},
		{"the album to Fi", wire.VisibilityInput{Audience: "people"}, "idle.album.placeholder", true, true, false, false, false, false},
		{"no rule", wire.VisibilityInput{}, "", true, true, true, true, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t, apitest.WithHousehold())
			pip := env.AsHouseholdKid(t)
			fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
			if c.thing != "" {
				rule := c.rule
				if rule.Audience == "people" {
					rule.PersonIDs = []int64{fi}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+c.thing, rule), http.StatusOK)
			}
			kept := wire.IdleSettings{Album: "placeholder", SlotSeconds: 20, BigSlotMinutes: 10, FadeSeconds: 3, Shuffle: false, DimPercent: 55}
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/idle/settings", kept), http.StatusOK)
			for who, r := range map[string]struct {
				client *apitest.Client
				sees   bool
			}{
				"a parent":          {env.AsParent(t), c.parent},
				"Fi":                {env.AsPerson(t, fi), c.fi},
				"Wren, a sibling":   {env.AsPerson(t, wren), c.wren},
				"the bare wall":     {env.AsDevice(t), c.wall},
				"a household kid":   {pip, c.wren},
				"a kid locked wall": {env.AsLockedWall(t), c.wall},
				"a read token":      {env.AsService(t, "read"), c.readToken},
				"a write token":     {env.AsService(t, "write"), c.writeToken},
			} {
				want := kept
				if !r.sees {
					want.Album = ""
				}
				if got := photosAs(t, r.client).Settings; got != want {
					t.Errorf("%s, in the photos: %+v, want %+v", who, got, want)
				}
				resp := apitest.Do(t, r.client, http.MethodGet, "/api/v1/idle/settings", nil)
				apitest.WantStatus(t, resp, http.StatusOK)
				if got := apitest.Decode[wire.IdleSettings](t, resp); got != want {
					t.Errorf("%s, on their own: %+v, want %+v", who, got, want)
				}
			}
		})
	}
}

// The photos answer says whether a wall with nobody signed in is answered the
// same as this reader: true only when a parent's rule treats the reader and
// the wall alike, over the source and the album both. A reader who sees
// nothing is answered the same as a wall that sees nothing. The flag tells a
// reader only that the wall differs, and a kid is never sent the name of an
// album they may not see, whatever it says.
func TestThePhotosSayWhetherTheWallGetsTheSame(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		things []string
		rules  []wire.VisibilityInput
		// same is the flag for each reader.
		parent, fi, wren, wall bool
		// fiNamed is whether Fi may be sent the album's name.
		fiNamed bool
	}{
		{name: "no rule", parent: true, fi: true, wren: true, wall: true, fiNamed: true},
		{
			name: "the source to Fi and not the wall", things: []string{"idle.photos"}, rules: []wire.VisibilityInput{{Audience: "people"}},
			parent: false, fi: false, wren: true, wall: true, fiNamed: true,
		},
		{
			name: "only the album to Fi and not the wall", things: []string{"idle.album.placeholder"}, rules: []wire.VisibilityInput{{Audience: "people"}},
			parent: false, fi: false, wren: true, wall: true, fiNamed: true,
		},
		{
			name: "the album to parents", things: []string{"idle.album.placeholder"}, rules: []wire.VisibilityInput{{Audience: "parents"}},
			parent: false, fi: true, wren: true, wall: true,
		},
		{
			name: "the source to parents", things: []string{"idle.photos"}, rules: []wire.VisibilityInput{{Audience: "parents"}},
			parent: false, fi: true, wren: true, wall: true,
		},
		{
			name: "the album to everyone, in a source for parents", things: []string{"idle.photos", "idle.album.placeholder"},
			rules:  []wire.VisibilityInput{{Audience: "parents"}, {Audience: "everyone"}},
			parent: true, fi: true, wren: true, wall: true, fiNamed: true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
			for i, thing := range c.things {
				rule := c.rules[i]
				if rule.Audience == "people" {
					rule.PersonIDs = []int64{fi}
				}
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing, rule), http.StatusOK)
			}
			kept := wire.IdleSettings{Album: "placeholder", SlotSeconds: 20, BigSlotMinutes: 10, FadeSeconds: 3, DimPercent: 55}
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/idle/settings", kept), http.StatusOK)
			for who, r := range map[string]struct {
				client *apitest.Client
				same   bool
			}{
				"a parent":      {env.AsParent(t), c.parent},
				"Fi":            {env.AsPerson(t, fi), c.fi},
				"Wren":          {env.AsPerson(t, wren), c.wren},
				"the bare wall": {env.AsDevice(t), c.wall},
			} {
				if got := photosAs(t, r.client).IsSameForWall; got != r.same {
					t.Errorf("%s: isSameForWall %v, want %v", who, got, r.same)
				}
			}
			// The album's name is the kid's only if they may see the album,
			// whatever the flag says.
			if got := photosAs(t, env.AsPerson(t, fi)).Settings.Album != ""; got != c.fiNamed {
				t.Errorf("Fi is sent the album's name: %v, want %v", got, c.fiNamed)
			}
		})
	}
}
