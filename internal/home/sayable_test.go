package home_test

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A module that is off has no sayings; one that is on has its own.
func TestLiveSayings(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	for name, d := range map[string]home.Deps{"no sources": {}, "no sayings": {Src: &home.Sources{}}} {
		if live, err := home.LiveSayings(ctx, d); err != nil || live != nil {
			t.Errorf("%s: %v, %v", name, live, err)
		}
	}
	db := storetest.Open(t)
	d := home.Deps{DB: db, Src: &home.Sources{Sayings: []home.Saying{
		{Kind: "grocery", Module: "meals"}, {Kind: "todo", Module: "me"},
	}}}
	kinds := func() []string {
		t.Helper()
		live, err := home.LiveSayings(ctx, d)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(live))
		for i := range live {
			out = append(out, live[i].Kind)
		}
		return out
	}
	if got := kinds(); !slices.Equal(got, []string{"grocery", "todo"}) {
		t.Errorf("nothing switched: %v", got)
	}
	if err := db.ModuleSwitch(ctx, "meals", false); err != nil {
		t.Fatal(err)
	}
	if got := kinds(); !slices.Equal(got, []string{"todo"}) {
		t.Errorf("meals off: %v", got)
	}
	if err := db.ModuleSwitch(ctx, "meals", true); err != nil {
		t.Fatal(err)
	}
	if got := kinds(); !slices.Equal(got, []string{"grocery", "todo"}) {
		t.Errorf("meals back on: %v", got)
	}
}
