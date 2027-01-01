package seed_test

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// design marks a table the seed never fills on purpose; gap marks one it
// should fill and does not yet. Each is followed by the reason.
const (
	design = "never seeded by design: "
	gap    = "gap, to be filled: "
)

// mayBeEmpty is every table the whole seed leaves empty, with its owner and
// why. A gap line goes when its owner seeds the table: the test fails until it
// does.
var mayBeEmpty = map[string]struct{ owner, reason string }{
	// Secrets and sign-ins: only a running server makes them.
	"api_tokens":                 {"platform", design + "a token is a secret a parent makes"},
	"device_claims":              {"platform", design + "an enrollment code is a hashed secret"},
	"claim_throttle":             {"platform", design + "counts a parent's wrong enrollment codes"},
	"setup_codes":                {"platform", design + "the printed setup code is a secret"},
	"setup_misses":               {"platform", design + "counts wrong setup codes"},
	"pin_sessions":               {"platform", design + "a sign-in by PIN, made by a running server"},
	"pin_misses":                 {"platform", design + "counts wrong PINs"},
	"pin_throttle":               {"platform", design + "counts wrong PINs per screen"},
	"pin_probe":                  {"platform", design + "counts PIN checks by an asker"},
	"integration_secrets":        {"platform", design + "sealed secrets of an outside system"},
	"integration_accounts":       {"platform", design + "sealed OAuth refresh tokens"},
	"integration_authorizations": {"platform", design + "an OAuth sign-in in progress"},
	"push_subscriptions":         {"platform", design + "a phone someone turned notices on for; a seeded one would be sent to"},
	"push_deliveries":            {"platform", design + "a notice on its way to a phone"},
	"push_state":                 {"platform", design + "the row the sending job makes"},
	"integrations":               {"platform", design + "a connected outside system would be called; nothing is sent out"},
	// State only a running server's jobs keep.
	"worker_state":       {"platform", design + "the job runner's own state"},
	"money_reads":        {"money", design + "how far the budget app's sync has read"},
	"movie_seerr_unread": {"movies", design + "the Seerr sync's failed reads"},
	"movie_answer_swaps": {"movies", design + "the Seerr sync's bookkeeping"},
	"movie_seerr_people": {"movies", design + "a parent says which Seerr user is which person, in Admin"},
	"idle_immich_albums": {"idle", design + "replaced hourly by the Immich sync, an outside service"},
	"idle_immich_photos": {"idle", design + "replaced hourly by the Immich sync, an outside service"},
	// The platform list has no reader yet.
	// No row is the default.
	"module_switches": {"platform", design + "no row means on; a row would switch a feature off"},
	"theme_shown":     {"themes", design + "no row means the dates pick the theme"},
	"plus_actions":    {"platform", design + "no row means the screen's own list; a parent arranges it"},
	// The pattern module, never on the wall.
	"example_plants":    {"example", design + "the pattern for a new module, not a feature"},
	"example_waterings": {"example", design + "the pattern for a new module, not a feature"},

	// A link names one of Goals' series, which only Goals knows.
	"project_goals": {"projects", gap + "no screen links a goal yet; the seed would need Goals to name a series"},
	// A budget link names one of Money's categories, which only a sync brings.
	"project_money": {"projects", gap + "no screen links a category yet; the seed would need Money's synced rows"},

	// Fitness: only a lift session going on lives here, and a fresh screen starts clean.
	"fitness_sessions":     {"fitness", design + "only a lift session going on, started at the gym"},
	"fitness_session_sets": {"fitness", design + "the sets of a lift session going on"},
}

// TestSeedFillsEveryTable runs the whole seed, as `make seed` does, and
// fails on a table left empty that is not on the list, and on a line of the
// list whose table has rows or is gone.
func TestSeedFillsEveryTable(t *testing.T) {
	t.Parallel()
	ts := moduletest.New(t)
	ts.Seeded(t)
	counts, err := ts.DB.TableRowCounts(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range counts {
		seen[c.Table] = true
		why, listed := mayBeEmpty[c.Table]
		switch {
		case c.Rows == 0 && !listed:
			t.Errorf("%s: the seed leaves it empty; seed it, or list it with its owner and why", c.Table)
		case c.Rows > 0 && listed:
			t.Errorf("%s: seeded now (%d rows); take its line off the list (%s, %s)", c.Table, c.Rows, why.owner, why.reason)
		}
	}
	for table, why := range mayBeEmpty {
		if !seen[table] {
			t.Errorf("%s: no such table; take its line off the list", table)
		}
		if why.owner == "" || why.reason == gap || why.reason == design ||
			(!strings.HasPrefix(why.reason, gap) && !strings.HasPrefix(why.reason, design)) {
			t.Errorf("%s: a line names its owner and a reason, a gap or why it is never seeded", table)
		}
	}
}

// TestASeededHouseIsNotAway: away mode is never seeded by design. Its two
// columns stay null, because a seeded wall would show nothing.
func TestASeededHouseIsNotAway(t *testing.T) {
	t.Parallel()
	ts := moduletest.New(t)
	ts.Seeded(t)
	away, err := ts.DB.AwayGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if away.On() || away.ByID != nil {
		t.Fatalf("the seed leaves the household away: %+v", away)
	}
}
