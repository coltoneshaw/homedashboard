package example_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The example declares one kind of list through home.Lister. The platform
// collects it under the example's id, a list of it is made and used through
// kit.Lists, and when the example is switched off its lists are not found.
func TestTheExampleDeclaresAListKind(t *testing.T) {
	t.Parallel()
	ts := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
	}))
	switchTo := func(on bool) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/modules/"+example.ID, map[string]bool{"isEnabled": on}),
			http.StatusOK)
	}
	switchTo(true)
	d := ts.Modules.Deps()
	var kind home.ListKind
	for _, k := range d.Src.ListKinds {
		if k.Module == example.ID {
			kind = k
		}
	}
	if kind.Key != "example.wishes" || kind.LabelName == "" {
		t.Fatalf("kinds = %+v, want example.wishes", d.Src.ListKinds)
	}
	alex := ts.Person(t, "Alex")
	ctx := auth.With(t.Context(), auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, PersonID: alex.ID, Role: auth.RoleParent}})
	lists := kit.Lists(d)
	l, err := lists.Make(ctx, &kit.MakeList{
		Name: "Wanted", Kind: kind.Key, WhoAdds: store.ListAddAnyone, Fields: []home.ListField{home.ListLabel}, Ticks: true, Audience: kit.Everyone(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := lists.Add(ctx, l.ID, &kit.ListRow{Name: "Fern", Label: "Corner shop"}); err != nil {
		t.Fatal(err)
	}
	switchTo(false)
	if _, err := lists.Get(ctx, l.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a list of a module that is off = %v, want not found", err)
	}
}
