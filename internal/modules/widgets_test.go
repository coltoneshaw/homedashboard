package modules_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// catalogueWidget is one widget as docs/catalogue.json lists it.
type catalogueWidget struct {
	ID            string `json:"id"`
	IsParentsOnly bool   `json:"isParentsOnly"`
	IsRepeatable  bool   `json:"isRepeatable"`
	HasChoices    bool   `json:"hasChoices"`
}

func readCatalogueWidgets(t *testing.T) map[string][]catalogueWidget {
	t.Helper()
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Modules []struct {
			ID      string            `json:"id"`
			Widgets []catalogueWidget `json:"widgets"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	out := map[string][]catalogueWidget{}
	for _, m := range catalogue.Modules {
		out[m.ID] = m.Widgets
	}
	return out
}

// Every widget the frontend has is one the server lists, under the same
// module, and the other way round: a tile of a widget the server does not
// know is shown to the parents alone, so a widget missing here would vanish
// from every other reader's board. A widget the frontend marks isParentsOnly
// is tied to a page, and a tie names a page there is.
func TestTheWidgetsMatchTheFrontend(t *testing.T) {
	t.Parallel()
	frontend := readCatalogueWidgets(t)
	all := modules.New(home.Deps{}).All()
	paths := map[string]bool{}
	for _, m := range all {
		for _, p := range m.Pages {
			paths[p.Path] = true
		}
	}
	seen := map[string]string{}
	for _, m := range all {
		server := map[string]modules.Widget{}
		for _, w := range m.Widgets {
			if other, ok := seen[w.ID]; ok {
				t.Errorf("%s: %s is also listed by %s", m.ID, w.ID, other)
			}
			seen[w.ID] = m.ID
			server[w.ID] = w
			if w.Seen != "" && w.Seen != modules.ParentsAlone && !paths[w.Seen] {
				t.Errorf("%s: %s is tied to %s, which no module has", m.ID, w.ID, w.Seen)
			}
		}
		if len(server) != len(frontend[m.ID]) {
			t.Errorf("%s: the server lists %d widgets, its manifest has %d", m.ID, len(server), len(frontend[m.ID]))
		}
		for _, w := range frontend[m.ID] {
			got, ok := server[w.ID]
			switch {
			case !ok:
				t.Errorf("%s: the manifest has %s and the server does not list it", m.ID, w.ID)
			case w.IsParentsOnly != (got.Seen != ""):
				t.Errorf("%s: %s is isParentsOnly %v in the manifest and tied to %q on the server", m.ID, w.ID, w.IsParentsOnly, got.Seen)
			}
		}
	}
}

// A widget tied to a page is seen by exactly whoever may open that page,
// never more: with no rule, the parents alone see the tiles the frontend
// marks isParentsOnly; a parent's rule on the page opens them, to the people
// it names and no one else. GET /modules sends the same answer.
func TestATiedWidgetIsNoLooserThanItsPage(t *testing.T) {
	t.Parallel()
	reg := modules.New(home.Deps{})
	var tied, alone, open []string
	for _, m := range reg.All() {
		for _, w := range m.Widgets {
			switch w.Seen {
			case "":
				open = append(open, w.ID)
			case modules.ParentsAlone:
				alone = append(alone, w.ID)
			case "/money":
				tied = append(tied, w.ID)
			default:
				t.Errorf("%s is tied to %s, which this test has no rows for", w.ID, w.Seen)
			}
		}
	}
	parents := []string{"a parent", "an admin token"}
	everyoneElse := []string{"the wall", "a kid", "a kid on their phone", "another kid", "a read token"}
	for _, tc := range []struct {
		name string
		rule func(kid int64) *store.VisibilityRule
		// may are the readers besides the parents who see a widget tied to
		// the Money page.
		may []string
	}{
		{"no rule", nil, nil},
		{"the page for everyone", func(int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}
		}, everyoneElse},
		{"the page for one kid", func(kid int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudiencePeople, PersonIDs: []int64{kid}}
		}, []string{"a kid", "a kid on their phone"}},
		{"the page for the parents", func(int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page", Audience: store.AudienceParents}
		}, nil},
		// A child's own Money screen is a different screen: opening it opens
		// none of the parents' tiles.
		{"the kid screen for everyone", func(int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "money.page.kid", Audience: store.AudienceEveryone}
		}, nil},
		// A widget for the parents alone stays theirs when its page is opened.
		{"the travel page for everyone", func(int64) *store.VisibilityRule {
			return &store.VisibilityRule{Thing: "chores.page.travel", Audience: store.AudienceEveryone}
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			kid, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Fi", Initial: "F", Color: "#0c8599", Role: "kid", Active: true})
			if err != nil {
				t.Fatal(err)
			}
			other, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Wren", Initial: "W", Color: "#e8590c", Role: "kid", SortOrder: 1, Active: true})
			if err != nil {
				t.Fatal(err)
			}
			if tc.rule != nil {
				if err := db.VisibilityPut(t.Context(), *tc.rule(kid.ID)); err != nil {
					t.Fatal(err)
				}
			}
			readers := map[string]auth.Principal{
				"a parent":             {Kind: auth.KindPIN, Role: auth.RoleParent},
				"an admin token":       {Kind: auth.KindService, Scope: auth.ScopeAdmin},
				"the wall":             {Kind: auth.KindDevice, DeviceID: 1},
				"a kid":                {Kind: auth.KindPIN, PersonID: kid.ID, Role: auth.RoleKid},
				"a kid on their phone": {Kind: auth.KindSSO, PersonID: kid.ID, Role: auth.RoleKid},
				"another kid":          {Kind: auth.KindPIN, PersonID: other.ID, Role: auth.RoleKid},
				"a read token":         {Kind: auth.KindService, Scope: auth.ScopeRead},
			}
			for name, viewer := range readers {
				sight, err := kit.SeesAs(t.Context(), db, viewer)
				if err != nil {
					t.Fatal(err)
				}
				want := slices.Contains(parents, name) || slices.Contains(tc.may, name)
				listed := reg.WidgetsFor(sight, nil)
				for _, id := range tied {
					if got := reg.SeesWidget(sight, id); got != want {
						t.Errorf("%s sees %s: %v, want %v", name, id, got, want)
					}
					if slices.Contains(listed, id) != want {
						t.Errorf("%s: GET /modules lists %s: %v, want %v", name, id, !want, want)
					}
				}
				for _, id := range alone {
					if reg.SeesWidget(sight, id) != slices.Contains(parents, name) || slices.Contains(listed, id) != slices.Contains(parents, name) {
						t.Errorf("%s: %s is for the parents alone", name, id)
					}
				}
				for _, id := range open {
					if !reg.SeesWidget(sight, id) || !slices.Contains(listed, id) {
						t.Errorf("%s does not see %s, which is for everyone", name, id)
					}
				}
				// A widget no module lists is the parents' alone, and is not
				// in anyone's list.
				if got := reg.SeesWidget(sight, "gone.widget"); got != slices.Contains(parents, name) {
					t.Errorf("%s sees a widget nobody lists: %v", name, got)
				}
				if slices.Contains(listed, "gone.widget") {
					t.Errorf("%s: GET /modules lists a widget nobody has", name)
				}
			}
		})
	}
}

// WidgetsFor is SeesWidget over every listed widget, in module order, and
// nothing else, for every reader.
func TestWidgetsForIsSeesWidget(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	reg := modules.New(home.Deps{})
	for name, viewer := range map[string]auth.Principal{
		"a parent":     {Kind: auth.KindSSO, Role: auth.RoleParent},
		"the wall":     {Kind: auth.KindDevice, DeviceID: 1},
		"a kid":        {Kind: auth.KindPIN, PersonID: 7, Role: auth.RoleKid},
		"a read token": {Kind: auth.KindService, Scope: auth.ScopeRead},
		"nobody":       {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sight, err := kit.SeesAs(t.Context(), db, viewer)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{}
			for _, m := range reg.All() {
				for _, w := range m.Widgets {
					if reg.SeesWidget(sight, w.ID) {
						want = append(want, w.ID)
					}
				}
			}
			if got := reg.WidgetsFor(sight, nil); !slices.Equal(got, want) {
				t.Errorf("WidgetsFor = %v, want %v", got, want)
			}
		})
	}
}

// A locked rule is the parents' and caps every rule under it, so a widget
// tied to a page reads as the parents' when that page, or a page it is
// under, has a locked rule, whatever rule the page itself has.
func TestALockedRuleKeepsATiedWidgetForTheParents(t *testing.T) {
	t.Parallel()
	reg := modules.Of(home.Deps{}, []modules.Module{{
		ID: "x", Name: "X",
		Pages:   []modules.Page{{Path: "/x"}, {Path: "/x/sub", Key: "sub", Name: "Sub", Under: "/x"}},
		Widgets: []modules.Widget{{ID: "x.top", Seen: "/x"}, {ID: "x.sub", Seen: "/x/sub"}},
	}})
	for _, tc := range []struct {
		name string
		// open is a rule for everyone set first, on a thing; "" for none.
		open string
		// locked is the thing a module then locks for the parents.
		locked string
		// want is, for x.top and x.sub, whether a reader who is not a parent
		// sees it.
		want [2]bool
	}{
		{"no rule", "", "", [2]bool{true, true}},
		{"the page locked", "", "x.page", [2]bool{false, false}},
		{"the sub page open, the page above locked", "x.page.sub", "x.page", [2]bool{false, false}},
		{"the sub page locked", "", "x.page.sub", [2]bool{true, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.Open(t)
			if tc.open != "" {
				if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: tc.open, Audience: store.AudienceEveryone}); err != nil {
					t.Fatal(err)
				}
			}
			if tc.locked != "" {
				if err := db.InTx(t.Context(), func(tx store.Tx) error {
					return store.VisibilityShowTx(t.Context(), tx, store.VisibilityRule{Thing: tc.locked, Audience: store.AudienceParents, Locked: true})
				}); err != nil {
					t.Fatal(err)
				}
			}
			kid, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Fi", Initial: "F", Color: "#0c8599", Role: "kid", Active: true})
			if err != nil {
				t.Fatal(err)
			}
			for name, viewer := range map[string]auth.Principal{
				"the wall":     {Kind: auth.KindDevice, DeviceID: 1},
				"a kid":        {Kind: auth.KindPIN, PersonID: kid.ID, Role: auth.RoleKid},
				"a read token": {Kind: auth.KindService, Scope: auth.ScopeRead},
				"a parent":     {Kind: auth.KindPIN, Role: auth.RoleParent},
			} {
				sight, err := kit.SeesAs(t.Context(), db, viewer)
				if err != nil {
					t.Fatal(err)
				}
				for i, id := range []string{"x.top", "x.sub"} {
					want := tc.want[i] || name == "a parent"
					if got := reg.SeesWidget(sight, id); got != want {
						t.Errorf("%s sees %s: %v, want %v", name, id, got, want)
					}
				}
			}
		})
	}
}

// The server knows which widgets go on a board once, as the screen does: a
// tile of one is refused under any other id, so a widget wrongly counted
// would be refused a board the screen could draw.
func TestTheWidgetsPlacedOnceMatchTheFrontend(t *testing.T) {
	t.Parallel()
	reg := modules.New(home.Deps{})
	for _, list := range readCatalogueWidgets(t) {
		for _, w := range list {
			if want := !w.IsRepeatable && !w.HasChoices; reg.PlacedOnce(w.ID) != want {
				t.Errorf("%s: PlacedOnce is %v, the manifest says %v", w.ID, !want, want)
			}
		}
	}
	if reg.PlacedOnce("nobody.has") {
		t.Error("a widget no module lists is not known to be placed once")
	}
}
