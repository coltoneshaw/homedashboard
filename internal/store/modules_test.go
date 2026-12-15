package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("04_modules", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if err := db.ModuleSwitch(ctx, "movies", false); err != nil {
			t.Errorf("switch module: %v", err)
		}
	})
}

func init() {
	registerRoundTrip("06_module_settings", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if err := db.ModuleSettingsSet(ctx, "meals", []byte(`{"store":"Costco"}`)); err != nil {
			t.Errorf("set module settings: %v", err)
		}
	})
}

func TestModuleSettings(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	got, err := db.ModuleSettings(ctx, "meals")
	if err != nil || string(got) != "{}" {
		t.Fatalf("before anything is set: %s, %v", got, err)
	}
	if err := db.ModuleSettingsSet(ctx, "meals", []byte(`{"store":"Costco"}`)); err != nil {
		t.Fatal(err)
	}
	if err := db.ModuleSettingsSet(ctx, "meals", []byte(`{"store":"Aldi"}`)); err != nil {
		t.Fatal(err)
	}
	if got, err = db.ModuleSettings(ctx, "meals"); err != nil || string(got) != `{"store": "Aldi"}` {
		t.Fatalf("after setting twice: %s, %v", got, err)
	}
	// The schema keeps it an object.
	if err := db.ModuleSettingsSet(ctx, "meals", []byte(`[1]`)); err == nil {
		t.Fatal("a list should be refused by the schema")
	}
}

func TestModuleSwitches(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	got, err := db.ModuleSwitches(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("before anyone switched anything: %v, %v", got, err)
	}
	if err := db.ModuleSwitch(ctx, "movies", false); err != nil {
		t.Fatal(err)
	}
	if err := db.ModuleSwitch(ctx, "house", true); err != nil {
		t.Fatal(err)
	}
	if err := db.ModuleSwitch(ctx, "movies", true); err != nil {
		t.Fatal(err)
	}
	if err := db.ModuleSwitch(ctx, "movies", false); err != nil {
		t.Fatal(err)
	}
	got, err = db.ModuleSwitches(ctx)
	if err != nil || len(got) != 2 || got["movies"] || !got["house"] {
		t.Fatalf("after switching: %v, %v", got, err)
	}
	if err := db.ModuleSwitch(ctx, "Not A Module", false); err == nil {
		t.Fatal("a key that is not a module id should be refused by the schema")
	}
}
