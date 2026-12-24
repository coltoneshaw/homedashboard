package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("10_integrations", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if err := db.IntegrationSet(ctx, "home_assistant", map[string]string{"url": "http://ha.local:8123"}); err != nil {
			t.Errorf("set integration: %v", err)
		}
	})
}

func TestIntegrations(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	// One nobody has set up has nothing, and is not an error.
	got, err := db.Integration(ctx, "home_assistant")
	if err != nil || len(got.Settings) != 0 || got.CheckedAt != nil {
		t.Fatalf("never set up: %+v, %v", got, err)
	}

	// A check on one with no settings keeps its own row.
	changed, err := db.IntegrationChecked(ctx, "strava", "It did not answer.", "unreachable", "")
	if err != nil || !changed {
		t.Fatalf("first check: changed %v, %v", changed, err)
	}
	// The same failure again is not news; coming back is.
	if changed, err = db.IntegrationChecked(ctx, "strava", "It did not answer.", "unreachable", ""); err != nil || changed {
		t.Fatalf("same failure again: changed %v, %v", changed, err)
	}
	if changed, err = db.IntegrationChecked(ctx, "strava", "", "", ""); err != nil || !changed {
		t.Fatalf("back up: changed %v, %v", changed, err)
	}
	strava, err := db.Integration(ctx, "strava")
	if err != nil || strava.OKAt == nil || strava.Failure != "" {
		t.Fatalf("after it came back: %+v, %v", strava, err)
	}
	// A later failure keeps when it last answered.
	if _, err = db.IntegrationChecked(ctx, "strava", strings.Repeat("x", 400), "unreachable", ""); err != nil {
		t.Fatal(err)
	}
	strava, err = db.Integration(ctx, "strava")
	if err != nil || strava.OKAt == nil || len(strava.Failure) != 300 {
		t.Fatalf("failing after working: ok at %v, failure of %d, %v", strava.OKAt, len(strava.Failure), err)
	}

	// A choice to wait for is a state, not a failure: nothing counts as
	// failed, a later answer or a change of settings forgets it.
	changed, err = db.IntegrationNeeds(ctx, "strava", "club", "Pick which club to use.")
	if err != nil || !changed {
		t.Fatalf("a choice to make: changed %v, %v", changed, err)
	}
	if changed, err = db.IntegrationNeeds(ctx, "strava", "club", "Pick which club to use."); err != nil || changed {
		t.Fatalf("the same choice again: changed %v, %v", changed, err)
	}
	strava, err = db.Integration(ctx, "strava")
	if err != nil || strava.NeedsField != "club" || strava.NeedsMessage != "Pick which club to use." ||
		strava.Failure != "" || strava.Failures != 0 || strava.FailureKind != "" || strava.OKAt == nil {
		t.Fatalf("waiting for a choice: %+v, %v", strava, err)
	}
	if changed, err = db.IntegrationChecked(ctx, "strava", "", "", ""); err != nil || !changed {
		t.Fatalf("answered after the choice: changed %v, %v", changed, err)
	}
	if strava, err = db.Integration(ctx, "strava"); err != nil || strava.NeedsField != "" {
		t.Fatalf("the choice after an answer: %+v, %v", strava, err)
	}

	// Setting it up forgets what was learned with the old settings.
	if err := db.IntegrationSet(ctx, "strava", map[string]string{"club": "family"}); err != nil {
		t.Fatal(err)
	}
	all, err := db.Integrations(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("list: %d, %v", len(all), err)
	}
	if s := all["strava"]; s.Settings["club"] != "family" || s.CheckedAt != nil || s.OKAt != nil || s.Failure != "" {
		t.Fatalf("after setting it up again: %+v", s)
	}
}

// The schema refuses what the API refuses.
func TestIntegrationsSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC)
	for name, row := range map[string][]any{
		"a key that is not one":    {"Home Assistant", `{}`, ""},
		"settings that are a list": {"strava", `[]`, ""},
		"a failure with no end":    {"strava", `{}`, strings.Repeat("x", 301)},
	} {
		err := store.Exec(ctx, db, "insert a bad integration", `
			INSERT INTO integrations (integration_key, settings, failure, updated_at) VALUES ($1, $2, $3, $4)`,
			row[0], row[1], row[2], now)
		if err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
