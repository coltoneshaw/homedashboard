package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestSettingsAreClamped(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		in   Settings
		want Settings
	}{
		{"the defaults stand", defaults(), defaults()},
		{"below the ranges", Settings{PushAfter: 0, BehindAfter: -4}, Settings{PushAfter: 1, BehindAfter: 2}},
		{"above the ranges", Settings{PushAfter: 40, BehindAfter: 40}, Settings{PushAfter: 11, BehindAfter: 12}},
		{"behind not above push", Settings{PushAfter: 5, BehindAfter: 5}, Settings{PushAfter: 5, BehindAfter: 6}},
		{"behind below push", Settings{PushAfter: 6, BehindAfter: 3}, Settings{PushAfter: 6, BehindAfter: 7}},
		{
			"the switch is kept",
			Settings{KeepStreaks: true, PushAfter: 2, BehindAfter: 3},
			Settings{KeepStreaks: true, PushAfter: 2, BehindAfter: 3},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.in.Valid(); got != tc.want {
				t.Errorf("Valid() = %+v, want %+v", got, tc.want)
			}
		})
	}

	// What is stored is read through Valid, and junk is the defaults.
	db := storetest.Open(t)
	for _, stored := range []string{`{"pushAfter": 0, "behindAfter": 99}`, `{"pushAfter": "two"}`} {
		if err := db.ModuleSettingsSet(t.Context(), moduleID, []byte(stored)); err != nil {
			t.Fatal(err)
		}
		got, err := kit.Settings(t.Context(), db, moduleID, defaults())
		if err != nil {
			t.Fatal(err)
		}
		if got != got.Valid() {
			t.Errorf("stored %s read as %+v, which is out of range", stored, got)
		}
	}
	if err := db.ModuleSettingsSet(t.Context(), moduleID, []byte(`{"pushAfter": "two", "behindAfter": 9}`)); err != nil {
		t.Fatal(err)
	}
	if got, err := kit.Settings(t.Context(), db, moduleID, defaults()); err != nil || got != defaults() {
		t.Errorf("junk read as %+v, %v; want the defaults", got, err)
	}
}
