package meals_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/mock/mealie"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	chickenTitle = "Sheet pan chicken and peppers" // dinner 0: has a picture
	salmonTitle  = "Baked salmon with broccoli"    // dinner 5: has none
	laterStill   = "2026-12-12T09:00:00.000000"
)

// photo is the address a recipe's card picture is asked for at.
func photo(id int64, token string) string {
	return fmt.Sprintf("/api/v1/meals/recipes/%d/image?size=card&v=%s", id, token)
}

func imagePath(id int64) string { return recipePath(id) + "/image" }

func mediaPath(n int) string {
	return "/api/media/recipes/" + meals.DinnerID(n) + "/images/min-original.webp"
}

func sampleImage(t *testing.T, n int) []byte {
	t.Helper()
	raw, err := meals.SampleImage(n, false)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// picture asks for a recipe's picture and reads the whole answer.
func picture(t *testing.T, c *apitest.Client, id int64, query string) (*http.Response, []byte) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, imagePath(id)+query, nil)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp, raw
}

// synced is a world that has read Mealie once.
func synced(t *testing.T) *world {
	t.Helper()
	w := newWorld(t, mealie.Token, "")
	if got := w.sync(t); got != http.StatusOK {
		t.Fatalf("sync answered %d", got)
	}
	return w
}

func TestAPictureIsServedToEveryReaderWhoMayReadTheRecipe(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	want := sampleImage(t, 0)
	readers := []struct {
		name   string
		client *apitest.Client
		status int
	}{
		{"a bare wall", w.env.AsDevice(t), http.StatusOK},
		{"a parent", w.env.AsParent(t), http.StatusOK},
		{"a kid", w.env.AsPerson(t, w.env.Person(t, "Fi").ID), http.StatusOK},
		{"nobody enrolled", w.env.Anonymous(), http.StatusUnauthorized},
	}
	for _, c := range readers {
		for _, query := range []string{"", "?size=card&v=dish0", "?v=other&w=1"} {
			t.Run(c.name+query, func(t *testing.T) {
				resp, got := picture(t, c.client, id, query)
				if resp.StatusCode != c.status {
					t.Fatalf("status %d, want %d", resp.StatusCode, c.status)
				}
				if c.status != http.StatusOK {
					return
				}
				if !bytes.Equal(got, want) {
					t.Error("the bytes are not the picture")
				}
				for header, value := range map[string]string{
					"Content-Type": "image/jpeg", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, max-age=31536000, immutable",
				} {
					if resp.Header.Get(header) != value {
						t.Errorf("%s is %q, want %q", header, resp.Header.Get(header), value)
					}
				}
				if resp.Header.Get("ETag") == "" {
					t.Error("no ETag")
				}
			})
		}
	}
	if n := w.mock.Calls(mediaPath(0)); n != 1 {
		t.Errorf("Mealie was asked %d times, want once: the rest come from our copy", n)
	}
}

func TestAnAskedAgainWithTheETagIsNotModified(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	wall := w.env.AsDevice(t)
	first, _ := picture(t, wall, id, "")
	etag := first.Header.Get("ETag")
	for header, want := range map[string]int{etag: http.StatusNotModified, "W/" + etag: http.StatusNotModified, `"other"`: http.StatusOK, "*": http.StatusNotModified} {
		resp, _ := picture(t, wall.With("If-None-Match", header), id, "")
		if resp.StatusCode != want {
			t.Errorf("If-None-Match %s answered %d, want %d", header, resp.StatusCode, want)
		}
	}
}

func TestNoPictureIsTheSameNotFoundAsAnUnknownRecipe(t *testing.T) {
	t.Parallel()
	w := synced(t)
	all := w.recipes(t)
	// An archived recipe that had one: Mealie lost it.
	gone := all["Soon gone"].ID
	w.mock.SetImage(mealie.GoneID, laterStill, "soon", sampleImage(t, 1))
	w.sync(t)
	w.mock.Drop(mealie.GoneID)
	w.sync(t)
	cases := []struct {
		name string
		id   int64
	}{
		{"a recipe with no picture", all[salmonTitle].ID},
		{"a recipe with notes only", all["Garden soup"].ID},
		{"an archived recipe", gone},
		{"an unknown recipe", 99999},
	}
	wall := w.env.AsDevice(t)
	var bodies []string
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp, got := picture(t, wall, c.id, "")
			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("status %d, want 404", resp.StatusCode)
			}
			bodies = append(bodies, strings.ReplaceAll(string(got), fmt.Sprint(c.id), "ID"))
		})
	}
	for _, b := range bodies[1:] {
		if b != bodies[0] {
			t.Errorf("the answers differ:\n%s\n%s", bodies[0], b)
		}
	}
	if n := w.mock.Calls("/api/media/recipes/" + mealie.GoneID + "/images/min-original.webp"); n != 0 {
		t.Errorf("Mealie was asked for a picture of an archived recipe %d times", n)
	}
}

func TestOnlyAJPEGOrAWebPOfAtMost2MiBIsKept(t *testing.T) {
	t.Parallel()
	webp := append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 40)...)
	jpegHead := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	cases := []struct {
		name    string
		raw     []byte
		kind    string
		kept    bool
		comment string
	}{
		{"a jpeg", append(append([]byte{}, jpegHead...), make([]byte, 100)...), "image/jpeg", true, ""},
		{"a webp", webp, "image/webp", true, ""},
		{"exactly 2 MiB", append(append([]byte{}, jpegHead...), make([]byte, 2<<20-len(jpegHead))...), "image/jpeg", true, ""},
		{"one byte over 2 MiB", append(append([]byte{}, jpegHead...), make([]byte, 2<<20-len(jpegHead)+1)...), "", false, ""},
		{"a png", append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 100)...), "", false, ""},
		{"a page of html", []byte("<html><script>alert(1)</script></html>"), "", false, ""},
		{"a riff that is not a webp", append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 40)...), "", false, ""},
		{"nothing", nil, "", false, ""},
	}
	// One world for the table: each case is a new picture under a new token,
	// so the cases are asked in order and not at once.
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			token := fmt.Sprintf("case%d", i)
			at := fmt.Sprintf("2026-12-%02dT09:00:00.000000", 10+i)
			w.mock.SetImage(meals.DinnerID(0), at, token, c.raw)
			w.sync(t)
			resp, got := picture(t, w.env.AsDevice(t), id, "")
			if !c.kept {
				// Nothing of it is kept: what is served is the picture before, if any.
				if n := count(t, w.env, "meal_recipe_images WHERE token = '"+token+"'"); n != 0 {
					t.Errorf("%d pictures kept under the refused token, want none", n)
				}
				if resp.StatusCode == http.StatusOK && bytes.Equal(got, c.raw) {
					t.Error("the refused bytes were served")
				}
				return
			}
			if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != c.kind || !bytes.Equal(got, c.raw) {
				t.Errorf("status %d, type %q, %d bytes; want 200, %q, %d", resp.StatusCode, resp.Header.Get("Content-Type"), len(got), c.kind, len(c.raw))
			}
		})
	}
}

func TestMealieDownServesWhatIsKept(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	wall := w.env.AsDevice(t)
	if resp, _ := picture(t, wall, id, ""); resp.StatusCode != http.StatusOK {
		t.Fatalf("first ask answered %d", resp.StatusCode)
	}
	w.mock.FailMedia(100)
	resp, got := picture(t, wall, id, "")
	if resp.StatusCode != http.StatusOK || !bytes.Equal(got, sampleImage(t, 0)) {
		t.Errorf("with Mealie down: status %d, %d bytes: the kept copy was not served", resp.StatusCode, len(got))
	}
	// A new picture that cannot be fetched leaves the old one in view.
	w.mock.SetImage(meals.DinnerID(0), laterStill, "newer", sampleImage(t, 2))
	w.sync(t)
	resp, got = picture(t, wall, id, "")
	if resp.StatusCode != http.StatusOK || !bytes.Equal(got, sampleImage(t, 0)) {
		t.Errorf("with a new picture unreachable: status %d: the old copy was not served", resp.StatusCode)
	}
}

func TestAFailedFetchIsNotTriedAgainAtOnceAndNothingIsKeptFromIt(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	wall := w.env.AsDevice(t)
	w.mock.FailMedia(1)
	for range 3 {
		if resp, _ := picture(t, wall, id, ""); resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status %d, want 404 with nothing kept", resp.StatusCode)
		}
	}
	if n := w.mock.Calls(mediaPath(0)); n != 1 {
		t.Errorf("Mealie was asked %d times, want once in ten minutes", n)
	}
	// A different picture is a different ask, tried at once.
	w.mock.SetImage(meals.DinnerID(0), laterStill, "retry", sampleImage(t, 3))
	w.sync(t)
	if resp, got := picture(t, wall, id, ""); resp.StatusCode != http.StatusOK || !bytes.Equal(got, sampleImage(t, 3)) {
		t.Errorf("the new picture answered %d", resp.StatusCode)
	}
}

func TestAskedTogetherThePictureIsFetchedOnce(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		client := w.env.AsDevice(t)
		go func() {
			defer wg.Done()
			resp, err := http.NewRequest(http.MethodGet, w.env.URL+imagePath(id), nil)
			if err != nil {
				return
			}
			client.Sign(resp)
			got, err := http.DefaultClient.Do(resp)
			if err != nil {
				return
			}
			_ = got.Body.Close()
			statuses[i] = got.StatusCode
		}()
	}
	wg.Wait()
	for i, s := range statuses {
		if s != http.StatusOK {
			t.Errorf("ask %d answered %d", i, s)
		}
	}
	if n := w.mock.Calls(mediaPath(0)); n != 1 {
		t.Errorf("Mealie was asked %d times, want once", n)
	}
}

func TestTheVersionChangesWhenMealieChangesThePicture(t *testing.T) {
	t.Parallel()
	w := synced(t)
	wall := w.env.AsDevice(t)
	before := w.recipes(t)[chickenTitle]
	if want := photo(before.ID, meals.SampleImageToken(0)); before.PhotoURL != want {
		t.Fatalf("photoUrl %q, want %q", before.PhotoURL, want)
	}
	if v := w.recipes(t)[salmonTitle].PhotoURL; v != "" {
		t.Errorf("a recipe with no picture has photoUrl %q", v)
	}
	first, _ := picture(t, wall, before.ID, "")

	w.mock.SetImage(meals.DinnerID(0), laterStill, "replaced", sampleImage(t, 4))
	w.sync(t)
	after := w.recipes(t)[chickenTitle]
	if after.PhotoURL != photo(before.ID, "replaced") {
		t.Fatalf("photoUrl %q after an update, want the one with v=replaced", after.PhotoURL)
	}
	resp, got := picture(t, wall.With("If-None-Match", first.Header.Get("ETag")), before.ID, "?size=card&v=replaced")
	if resp.StatusCode != http.StatusOK || !bytes.Equal(got, sampleImage(t, 4)) {
		t.Errorf("the old ETag answered %d: the new picture was not sent", resp.StatusCode)
	}
	if resp.Header.Get("ETag") == first.Header.Get("ETag") {
		t.Error("the new picture has the old ETag")
	}
	if n := count(t, w.env, "meal_recipe_images"); n != 1 {
		t.Errorf("%d pictures kept, want the one", n)
	}

	// Taken off in Mealie: no version, no picture, nothing kept.
	w.mock.SetImage(meals.DinnerID(0), "2026-12-13T09:00:00.000000", "", nil)
	w.sync(t)
	if v := w.recipes(t)[chickenTitle].PhotoURL; v != "" {
		t.Errorf("photoUrl %q after the picture was taken off", v)
	}
	if resp, _ := picture(t, wall, before.ID, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("status %d, want 404", resp.StatusCode)
	}
	if n := count(t, w.env, "meal_recipe_images"); n != 0 {
		t.Errorf("%d pictures kept, want none", n)
	}
}

func TestAPlanDayCarriesItsRecipesVersion(t *testing.T) {
	t.Parallel()
	w := synced(t)
	all := w.recipes(t)
	today := todayOf(t, w.env)
	parent := w.env.AsParentWithPIN(t)
	for i, title := range []string{chickenTitle, salmonTitle} {
		if resp := putDay(t, parent, today.AddDays(i), wire.SetMealPlanDay{RecipeID: i64(all[title].ID)}); resp.StatusCode != http.StatusOK {
			t.Fatalf("planning %s answered %d", title, resp.StatusCode)
		}
	}
	if resp := putDay(t, parent, today.AddDays(2), wire.SetMealPlanDay{Title: str("Pizza night")}); resp.StatusCode != http.StatusOK {
		t.Fatalf("planning a title answered %d", resp.StatusCode)
	}
	days := readDays(t, w.env.AsDevice(t), today, today.AddDays(3))
	for i, want := range []string{photo(all[chickenTitle].ID, meals.SampleImageToken(0)), "", "", ""} {
		if days[i].PhotoURL != want {
			t.Errorf("day %d has photoUrl %q, want %q", i, days[i].PhotoURL, want)
		}
	}
}

func TestASourceIdThatIsNotAMealieIdIsNeverPutInAPath(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := upsert(t, w.env, stew(func(r *meals.SourceRecipe) {
		r.SourceID = "../../users/self"
		r.ImageToken = "tok"
	}))
	before := w.mock.Calls("/api/users/self")
	resp, _ := picture(t, w.env.AsDevice(t), id, "")
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status %d, want 404", resp.StatusCode)
	}
	if n := w.mock.Calls("/api/users/self"); n != before {
		t.Error("Mealie was asked something the stored id led to")
	}
}

func TestATokenThatIsNotAPlainOneIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	for _, token := range []string{"a/b", "a b", "../x", strings.Repeat("a", 65), "é"} {
		t.Run(token, func(t *testing.T) {
			if _, err := meals.Upsert(t.Context(), w.env.DB, stew(func(r *meals.SourceRecipe) { r.ImageToken = token })); err == nil {
				t.Error("the recipe was kept")
			}
		})
	}
}

func TestTheSeedKeepsPicturesThatTravelTheSameRoute(t *testing.T) {
	t.Parallel()
	w := newWorld(t, mealie.Token, "")
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: w.env.DB, Clock: w.env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	for range 2 {
		if err := new(meals.Service).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}
	// Mealie does not need to be there for a seeded wall.
	w.mock.FailMedia(100)
	wall := w.env.AsDevice(t)
	got := w.recipes(t)
	kept := 0
	for n, d := range meals.Dinners() {
		r := got[d.Title]
		resp, raw := picture(t, wall, r.ID, "")
		want := ""
		if token := meals.SampleImageToken(n); token != "" {
			want = photo(r.ID, token)
		}
		if r.PhotoURL != want {
			t.Errorf("%s has photoUrl %q, want %q", d.Title, r.PhotoURL, want)
		}
		if meals.SampleImageToken(n) == "" {
			if resp.StatusCode != http.StatusNotFound {
				t.Errorf("%s: status %d, want 404", d.Title, resp.StatusCode)
			}
			continue
		}
		kept++
		if resp.StatusCode != http.StatusOK || !bytes.Equal(raw, sampleImage(t, n)) {
			t.Errorf("%s: status %d: not the drawn picture", d.Title, resp.StatusCode)
		}
		if resp, big := picture(t, wall, r.ID, "?size=full"); resp.StatusCode != http.StatusOK || len(big) <= len(raw) {
			t.Errorf("%s: the full size answered %d with %d bytes against %d", d.Title, resp.StatusCode, len(big), len(raw))
		}
	}
	if n := count(t, w.env, "meal_recipe_images"); n != kept*2 {
		t.Errorf("%d pictures kept after two seeds, want %d: two sizes each", n, kept*2)
	}
	// A sync after the seed finds the pictures current and fetches none.
	w.mock.FailMedia(0)
	w.sync(t)
	if n := w.mock.Calls(mediaPath(0)); n != 0 {
		t.Errorf("a sync after the seed asked for a picture %d times", n)
	}
}

func TestThePictureTableHoldsOnlyWhatTheRouteServes(t *testing.T) {
	t.Parallel()
	w := synced(t)
	id := w.recipes(t)[chickenTitle].ID
	for name, sql := range map[string]string{
		"a png":     `UPDATE meal_recipe_images SET content_type = 'image/png'`,
		"too large": `UPDATE meal_recipe_images SET bytes = decode(repeat('00', 2097153), 'hex')`,
		"empty":     `UPDATE meal_recipe_images SET bytes = ''::bytea`,
	} {
		t.Run(name, func(t *testing.T) {
			picture(t, w.env.AsDevice(t), id, "")
			if err := store.Exec(t.Context(), w.env.DB, "break", sql); err == nil {
				t.Error("the table took it")
			}
		})
	}
}

func TestThePictureComesInTwoSizesFromMealiesOwn(t *testing.T) {
	t.Parallel()
	w := synced(t)
	r := w.recipes(t)[chickenTitle]
	wall := w.env.AsDevice(t)
	full, err := meals.SampleImage(0, true)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		query  string
		status int
		want   []byte
	}{
		{"", http.StatusOK, sampleImage(t, 0)},
		{"?size=card", http.StatusOK, sampleImage(t, 0)},
		{"?size=full", http.StatusOK, full},
		{"?size=tiny", http.StatusUnprocessableEntity, nil},
		{"?size=../x", http.StatusUnprocessableEntity, nil},
	}
	for _, c := range cases {
		t.Run(c.query, func(t *testing.T) {
			resp, got := picture(t, wall, r.ID, c.query)
			if resp.StatusCode != c.status || (c.want != nil && !bytes.Equal(got, c.want)) {
				t.Errorf("status %d, %d bytes; want %d, %d", resp.StatusCode, len(got), c.status, len(c.want))
			}
		})
	}
	if n, f := w.mock.Calls(mediaPath(0)), w.mock.Calls("/api/media/recipes/"+meals.DinnerID(0)+"/images/original.webp"); n != 1 || f != 1 {
		t.Errorf("Mealie was asked %d and %d times, want once for each size", n, f)
	}
	if len(full) > 2<<20 {
		t.Error("the drawn full picture is over the cap")
	}
	// The recipe itself carries the address, and the list the same.
	one := read(t, w.env, r.ID, "")
	if want := strings.Replace(r.PhotoURL, "size=card", "size=full", 1); one.PhotoFullURL != want {
		t.Errorf("photoFullUrl is %q, want %q", one.PhotoFullURL, want)
	}
	if one.PhotoURL != r.PhotoURL || r.PhotoURL != photo(r.ID, meals.SampleImageToken(0)) {
		t.Errorf("photoUrl is %q in the list and %q on the recipe", r.PhotoURL, one.PhotoURL)
	}
}

func TestFullIsTheCardWhenMealiesOriginalIsNotUsable(t *testing.T) {
	t.Parallel()
	jpegHead := []byte{0xFF, 0xD8, 0xFF, 0xE0}
	cases := []struct {
		name string
		// original is what Mealie's original.webp holds; nil for none.
		original []byte
	}{
		{"over the cap", append(append([]byte{}, jpegHead...), make([]byte, 2<<20)...)},
		{"missing", nil},
		{"not an image", []byte("<html>no</html>")},
	}
	w := synced(t)
	r := w.recipes(t)[chickenTitle]
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w.mock.SetImages(meals.DinnerID(0), fmt.Sprintf("2026-12-%02dT09:00:00.000000", 10+i), fmt.Sprintf("odd%d", i), sampleImage(t, 0), c.original)
			w.sync(t)
			wall := w.env.AsDevice(t)
			resp, got := picture(t, wall, r.ID, "?size=full")
			if resp.StatusCode != http.StatusOK || !bytes.Equal(got, sampleImage(t, 0)) {
				t.Fatalf("full answered %d with %d bytes: not the card", resp.StatusCode, len(got))
			}
			card, _ := picture(t, wall, r.ID, "?size=card")
			if resp.Header.Get("Content-Type") != card.Header.Get("Content-Type") || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Error("the headers are not the card's")
			}
			if resp.Header.Get("ETag") != card.Header.Get("ETag") {
				t.Error("the card's bytes have another ETag under full")
			}
			// Asked again within ten minutes Mealie is not asked for the original again.
			before := w.mock.Calls("/api/media/recipes/" + meals.DinnerID(0) + "/images/original.webp")
			picture(t, wall, r.ID, "?size=full")
			if n := w.mock.Calls("/api/media/recipes/" + meals.DinnerID(0) + "/images/original.webp"); n != before {
				t.Errorf("the original was asked for again: %d, then %d", before, n)
			}
		})
	}
	t.Run("no picture at all", func(t *testing.T) {
		r := w.recipes(t)[salmonTitle]
		if resp, _ := picture(t, w.env.AsDevice(t), r.ID, "?size=full"); resp.StatusCode != http.StatusNotFound {
			t.Errorf("status %d, want 404", resp.StatusCode)
		}
	})
}
