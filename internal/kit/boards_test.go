package kit_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// The made board's page is the route the web draws a made board at, so a
// date that points at one lands on it.
func TestTheMadeBoardPageIsTheWebsRoute(t *testing.T) {
	t.Parallel()
	app, err := os.ReadFile("../../web/src/app/App.tsx")
	if err != nil {
		t.Fatal(err)
	}
	if route := "path=" + strconv.Quote(kit.MadeBoardPage); !strings.Contains(string(app), route) {
		t.Errorf("App.tsx has no route %s", route)
	}
}

// A board's page is the made board's page with its key, and only such a
// path reads back as a board.
func TestABoardsPageReadsBack(t *testing.T) {
	t.Parallel()
	var boards kit.BoardsKit
	if got := boards.Page("trip-2027"); got != "/boards/trip-2027" {
		t.Errorf("page: %q", got)
	}
	for _, tc := range []struct {
		path string
		key  string
		ok   bool
	}{
		{"/boards/trip-2027", "trip-2027", true},
		{"/boards/", "", false},
		{"/boards/a/b", "", false},
		{"/boards", "", false},
		{"/chores/travel", "", false},
		{"/x/boards/a", "", false},
	} {
		key, ok := kit.MadeBoardAt(tc.path)
		if ok != tc.ok || (ok && key != tc.key) {
			t.Errorf("%s: %q %v, want %q %v", tc.path, key, ok, tc.key, tc.ok)
		}
	}
}
