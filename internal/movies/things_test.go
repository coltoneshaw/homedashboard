package movies_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type filmAge struct {
	title string
	age   movies.Age
}

var shelf = []filmAge{
	{"Toy Story", movies.AgeEveryone},
	{"Moana", movies.AgeSevenUp},
	{"Alien", movies.AgeGrownUps},
}

func setRule(t *testing.T, env *apitest.Env, thing string, in wire.VisibilityInput) {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing, in)
	apitest.WantStatus(t, resp, http.StatusOK)
}

func titles(items []filmAge) []string {
	out := make([]string, 0, len(items))
	for _, f := range items {
		out = append(out, f.title)
	}
	return out
}

// world builds the server and the five kinds of reader.
func world(t *testing.T) (*apitest.Env, *movies.Service, map[string]context.Context, int64, int64) {
	t.Helper()
	env := moduletest.New(t)
	svc := movies.New(home.Deps{DB: env.DB, Clock: env.Clock})
	fi, wren := env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	alex := env.Person(t, "Alex").ID
	as := func(p auth.Principal) context.Context {
		return auth.With(t.Context(), auth.Identity{Principal: p})
	}
	return env, svc, map[string]context.Context{
		"parent":  as(auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent, PersonID: alex}),
		"fi":      as(auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: fi}),
		"wren":    as(auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: wren}),
		"wall":    as(auth.Principal{Kind: auth.KindDevice}),
		"visitor": t.Context(),
	}, fi, wren
}

func TestWhoSeesWhichFilms(t *testing.T) {
	t.Parallel()
	env, svc, readers, fi, _ := world(t)

	type want struct {
		titles []string
		kept   bool
	}
	check := func(t *testing.T, step string, wants map[string]want) {
		t.Helper()
		for name, w := range wants {
			got, kept, err := movies.Visible(readers[name], svc, shelf, func(f filmAge) movies.Age { return f.age })
			if err != nil {
				t.Fatal(err)
			}
			if g := titles(got); !slices.Equal(g, w.titles) || kept != w.kept {
				t.Errorf("%s: %s sees %v kept %v, want %v kept %v", step, name, g, kept, w.titles, w.kept)
			}
		}
	}
	all := []string{"Toy Story", "Moana", "Alien"}
	notGrown := []string{"Toy Story", "Moana"}

	// Out of the box Grown-ups is for the parents.
	check(t, "default", map[string]want{
		"parent": {all, false}, "fi": {notGrown, true}, "wren": {notGrown, true},
		"wall": {notGrown, true}, "visitor": {notGrown, true},
	})

	// A parent opens Grown-ups to Fi alone.
	setRule(t, env, "movies.films.grownups", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
	check(t, "grown-ups to Fi", map[string]want{
		"parent": {all, false}, "fi": {all, false}, "wren": {notGrown, true},
		"wall": {notGrown, true}, "visitor": {notGrown, true},
	})

	// Closing 7 and up hides those from kids, and Fi keeps Grown-ups through
	// the nearer rule.
	setRule(t, env, "movies.films.sevenup", wire.VisibilityInput{Audience: "parents"})
	check(t, "7 and up closed", map[string]want{
		"parent": {all, false}, "fi": {[]string{"Toy Story", "Alien"}, true}, "wren": {[]string{"Toy Story"}, true},
		"wall": {[]string{"Toy Story"}, true}, "visitor": {[]string{"Toy Story"}, true},
	})
}

func TestClosingFilmsHidesEveryFilm(t *testing.T) {
	t.Parallel()
	env, svc, readers, _, _ := world(t)
	setRule(t, env, "movies.films", wire.VisibilityInput{Audience: "parents"})
	age := func(f filmAge) movies.Age { return f.age }
	for _, name := range []string{"fi", "wren", "wall", "visitor"} {
		got, kept, err := movies.Visible(readers[name], svc, shelf, age)
		if err != nil || len(got) != 0 || !kept {
			t.Errorf("%s sees %v kept %v err %v, want none kept", name, titles(got), kept, err)
		}
	}
	got, kept, err := movies.Visible(readers["parent"], svc, shelf, age)
	if err != nil || len(got) != len(shelf) || kept {
		t.Errorf("parent sees %v kept %v err %v, want all not kept", titles(got), kept, err)
	}
}

func TestMay(t *testing.T) {
	t.Parallel()
	_, svc, readers, _, _ := world(t)
	tests := []struct {
		reader string
		age    movies.Age
		want   bool
	}{
		{"parent", movies.AgeGrownUps, true},
		{"fi", movies.AgeEveryone, true},
		{"fi", movies.AgeSevenUp, true},
		{"fi", movies.AgeGrownUps, false},
		{"wall", movies.AgeSevenUp, true},
		{"wall", movies.AgeGrownUps, false},
		{"visitor", movies.AgeEveryone, true},
		{"visitor", movies.AgeGrownUps, false},
		{"fi", movies.Age("kids"), false},
		{"parent", movies.Age("kids"), true},
	}
	for _, tc := range tests {
		t.Run(tc.reader+" "+string(tc.age), func(t *testing.T) {
			t.Parallel()
			got, err := svc.May(readers[tc.reader], tc.age)
			if err != nil || got != tc.want {
				t.Fatalf("May = %v, %v, want %v", got, err, tc.want)
			}
		})
	}
}

func TestTheThingsAreInAdmin(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	open := map[string]bool{}
	parent := map[string]string{}
	for _, th := range apitest.Decode[wire.Visibility](t, resp).Things {
		parent[th.ID] = th.Parent
		open[th.ID] = th.Effective.Audience == "everyone"
	}
	if parent["movies.films.sevenup"] != "movies.films" || parent["movies.films.grownups"] != "movies.films" {
		t.Fatalf("nesting: %v", parent)
	}
	if !open["movies.films"] || !open["movies.films.sevenup"] || open["movies.films.grownups"] {
		t.Fatalf("starting audiences: %v", open)
	}
}
