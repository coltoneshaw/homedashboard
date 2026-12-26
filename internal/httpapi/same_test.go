package httpapi

import (
	"bytes"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// sameQueries are the queries a marked route is also read with, beside none:
// each is compared with itself across readers.
var sameQueries = map[string][]string{
	"get-news-headlines": {"count=3"},
	"get-stock-quotes":   {"symbols=AAPL,VTI"},
}

// Every route marked kit.SameForEveryone answers every reader of a screen
// alike: status and body, byte for byte. The family is the seeded one, with
// a custom theme shown, visibility rules that hide things from the kids and
// from the wall, a
// child's page locked, and kid lock off and then on. The readers are the
// wall with nobody on it, two children, a parent by PIN and a parent through
// the household sign-in. A route that differs only when a rule exists, or
// only for one reader, fails here, and is left unmarked.
func TestSameForEveryoneIsTheSameForEveryone(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	ts := newTestServer(t, func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = secret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-Test-User"
		cfg.SSOGroupsHeader = "X-Test-Groups"
		cfg.SSOParentGroup = "parents"
	})
	ts.Seeded(t)
	alex, jo, fi, wren := ts.Person(t, "Alex"), ts.Person(t, "Jo"), ts.Person(t, "Fi"), ts.Person(t, "Wren")
	parent := ts.AsParent(t)

	// A custom theme with a banner, so GET /themes carries a name, a look and
	// a greeting to every reader, and it is the one shown.
	ours := wire.ThemeCopyInput{CopiedFrom: "christmas", Name: "Our winter", Look: everydayLook()}
	ours.Look.Banner = &wire.ThemeBanner{
		Fill:     []string{"#fff0f0", "#ffd9d9", "#f5b0b0", "#e98484", "#d94f4f", "#c92a2a", "#b02323", "#931c1c", "#741515", "#540e0e"},
		Greeting: "Happy holidays",
	}
	made := apitest.Do(t, parent, http.MethodPost, "/api/v1/themes", ours)
	apitest.WantStatus(t, made, http.StatusCreated)
	themes := apitest.Decode[wire.Themes](t, made).Themes
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/themes/shown",
		wire.ThemeShownInput{Theme: themes[len(themes)-1].Key}), http.StatusOK)

	// Jo is who the household sign-in reports. A parent changes only their own.
	subject := "jo"
	apitest.WantStatus(t, apitest.Do(t, ts.AsPerson(t, jo.ID), http.MethodPut, "/api/v1/people/"+itoa(jo.ID), wire.PersonInput{
		Name: jo.Name, Initial: jo.Initial, Color: jo.Color, Role: jo.Role, SSOSubject: &subject,
		SortOrder: jo.SortOrder, Active: true,
	}), http.StatusOK)
	// Wren's page is locked.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/people/"+itoa(wren.ID), wire.PersonInput{
		Name: wren.Name, Initial: wren.Initial, Color: wren.Color, Role: wren.Role,
		SortOrder: wren.SortOrder, Active: true, BoardLocked: true,
	}), http.StatusOK)
	// A locked thing is the parents' for good and takes no rule, so only the
	// open ones are given each audience.
	var things []wire.VisibleThing
	for _, thing := range apitest.Decode[wire.Visibility](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/visibility", nil)).Things {
		if thing.Rule == nil || !thing.Rule.IsLocked {
			things = append(things, thing)
		}
	}
	if len(things) < 3 {
		t.Fatalf("the seeded family has %d things to hide; want some of each kind", len(things))
	}
	// Three passes, each giving every thing a parent can show to some of the
	// family the same audience: the parents alone, Fi alone, everyone. A
	// handler that asked kit.Sees about any one thing would differ in one.
	rules := []struct {
		name string
		rule wire.VisibilityInput
	}{
		{"everything for the parents alone", wire.VisibilityInput{Audience: "parents"}},
		{"everything for Fi alone", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi.ID}}},
		{"everything for everyone", wire.VisibilityInput{Audience: "everyone"}},
	}

	readers := []struct {
		name string
		c    *apitest.Client
	}{
		{"the wall with nobody on it", ts.AsDevice(t)},
		{"Fi", ts.AsPerson(t, fi.ID)},
		{"Wren", ts.AsPerson(t, wren.ID)},
		{"Alex by PIN", ts.AsPerson(t, alex.ID)},
		{"Jo through the household sign-in", ts.Anonymous().
			With("X-HD-Proxy-Secret", secret).With("X-Test-User", subject).With("X-Test-Groups", "family|parents")},
		{"a token that only reads", ts.AsService(t, "read")},
	}
	// A caller nobody signed in or enrolled is refused every route a wall
	// may read, so it is compared only where the route is open to anyone.
	nobody := ts.Anonymous()

	var marked []*huma.Operation
	for _, item := range ts.Server.api.OpenAPI().Paths {
		if item.Get != nil && kit.IsSameForEveryone(item.Get) {
			marked = append(marked, item.Get)
		}
	}
	if len(marked) == 0 {
		t.Fatal("no route is marked SameForEveryone")
	}

	read := func(c *apitest.Client, url string) string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, url, nil)
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.Status + "\n" + string(bytes.TrimSpace(body))
	}

	for _, pass := range rules {
		for _, thing := range things {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing.ID, pass.rule), http.StatusOK)
		}
		for _, isLocked := range []bool{false, true} {
			for _, r := range readers {
				if r.c.DeviceID != 0 {
					if _, err := ts.DB.DeviceSetLocked(t.Context(), r.c.DeviceID, isLocked); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, op := range marked {
				for _, query := range append([]string{""}, sameQueries[op.OperationID]...) {
					url := "/api/v1" + op.Path
					if query != "" {
						url += "?" + query
					}
					first := read(readers[0].c, url)
					// Each is a real answer, not a refusal every reader shares.
					if !strings.HasPrefix(first, "200 ") {
						t.Errorf("%s answers the wall %s", url, clip(first))
					}
					others := readers[1:]
					if need, _ := kit.CapOf(op); need == auth.CapPublic {
						others = append(others, struct {
							name string
							c    *apitest.Client
						}{"a caller nobody signed in", nobody})
					}
					for _, r := range others {
						if got := read(r.c, url); got != first {
							t.Errorf("%s (%s, kid lock %v) answers %s differently from %s:\n%s\nagainst\n%s",
								url, pass.name, isLocked, r.name, readers[0].name, clip(got), clip(first))
						}
					}
				}
			}
		}
	}
	// The sun has a place in the seeded family, so its answer is a real one.
	if sun := read(readers[0].c, "/api/v1/sun"); !strings.Contains(sun, `"configured":true`) {
		t.Errorf("the sun is compared with no place set: %s", clip(sun))
	}
}

func clip(s string) string {
	if len(s) > 400 {
		return s[:400] + "..."
	}
	return s
}

// A mark that cannot hold stops the server at start.
func TestSameForEveryoneIsRefusedWhereItCannotHold(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		op   huma.Operation
		want string
	}{
		{"a write", kit.Op("x", http.MethodPut, "/x", "X", "X", auth.CapWall, kit.SameForEveryone()), "is not a GET"},
		{"a parent's read", kit.Op("x", http.MethodGet, "/x", "X", "X", auth.CapParent, kit.SameForEveryone()), "needs more than a wall"},
		{"a person in the path", withParam(kit.Op("x", http.MethodGet, "/x/{personId}", "X", "X", auth.CapWall, kit.SameForEveryone()), "path", "personId"), "names a person"},
		{"a person in the query", withParam(kit.Op("x", http.MethodGet, "/x", "X", "X", auth.CapWall, kit.SameForEveryone()), "query", "personId"), "names a person"},
		{"a page of one person", kit.Op("x", http.MethodGet, "/boards/me", "X", "X", auth.CapWall, kit.SameForEveryone()), "names a person"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, tc.want) {
					t.Fatalf("panic %q, want one that says %q", got, tc.want)
				}
			}()
			kit.CheckSame(&tc.op)
		})
	}
	fine := kit.Op("x", http.MethodGet, "/x", "X", "X", auth.CapWall, kit.SameForEveryone())
	kit.CheckSame(&fine)
	if fine.Extensions["x-same-for-everyone"] != true {
		t.Fatal("a mark that holds is not in the document")
	}
}

func withParam(o huma.Operation, in, name string) huma.Operation {
	o.Parameters = append(o.Parameters, &huma.Param{In: in, Name: name})
	return o
}
