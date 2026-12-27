package store_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("03_boards", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		_, err := db.BoardPut(ctx, "today", []store.BoardItem{
			{ID: "calendar.day", Widget: "calendar.day", Cols: 2, Rows: 3},
		}, &store.BoardGrid{Across: 7, Down: 3}, nil)
		if err != nil {
			t.Errorf("put board: %v", err)
		}
	})
}

func TestBoards(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	if _, err := db.BoardGet(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a board nobody arranged: %v, want ErrNotFound", err)
	}

	first := []store.BoardItem{
		{ID: "calendar.day", Widget: "calendar.day", Cols: 2, Rows: 3},
		{ID: "goals.goal:g-camp", Widget: "goals.goal", Cols: 2, Rows: 1, Settings: []byte(`{"goalId": "g-camp"}`)},
	}
	if _, err := db.BoardPut(ctx, "today", first, &store.BoardGrid{Across: 7, Down: 3}, nil); err != nil {
		t.Fatal(err)
	}
	got, err := db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || got.Items[0].ID != "calendar.day" || got.Items[1].Cols != 2 ||
		string(got.Items[1].Settings) != `{"goalId": "g-camp"}` || got.Items[0].Settings != nil {
		t.Fatalf("read back: %+v", got.Items)
	}
	if got.Grid == nil || *got.Grid != (store.BoardGrid{Across: 7, Down: 3}) {
		t.Fatalf("the grid read back: %+v", got.Grid)
	}

	// Putting again replaces the whole arrangement, order included.
	second := []store.BoardItem{first[1], {ID: "meals.week", Widget: "meals.week", Cols: 1, Rows: 1}, first[0]}
	if _, err := db.BoardPut(ctx, "today", second, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err = db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 3 || got.Items[0].ID != "goals.goal:g-camp" || got.Items[2].ID != "calendar.day" {
		t.Fatalf("after replacing: %+v", got.Items)
	}
	if got.Grid != nil {
		t.Fatalf("a put with no grid kept one: %+v", got.Grid)
	}

	// One tile cannot be on a board twice, and a refused put changes nothing.
	twice := []store.BoardItem{first[0], first[0]}
	if _, err := db.BoardPut(ctx, "today", twice, nil, nil); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("the same tile twice: %v, want ErrConflict", err)
	}
	if got, err = db.BoardGet(ctx, "today"); err != nil || len(got.Items) != 3 {
		t.Fatalf("after a refused put: %+v, %v", got.Items, err)
	}

	// A shape the wall has no cell for is refused by the schema.
	if _, err := db.BoardPut(ctx, "today", []store.BoardItem{{ID: "x.y", Widget: "x.y", Cols: 5, Rows: 1}}, nil, nil); err == nil {
		t.Fatal("five columns wide should be refused")
	}

	// A grid wider than a tile can be read at is refused by the schema.
	if _, err := db.BoardPut(ctx, "today", second, &store.BoardGrid{Across: 9, Down: 3}, nil); err == nil {
		t.Fatal("nine across should be refused")
	}

	// An empty board is still an arranged one.
	if _, err := db.BoardPut(ctx, "goals", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, err = db.BoardGet(ctx, "goals"); err != nil || len(got.Items) != 0 {
		t.Fatalf("an emptied board: %+v, %v", got.Items, err)
	}

	if err := db.BoardDelete(ctx, "today"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BoardGet(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("after forgetting: %v, want ErrNotFound", err)
	}
	if err := db.BoardDelete(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("forgetting twice: %v, want ErrNotFound", err)
	}
}

func week(masks ...int) []int {
	h := make([]int, 7)
	copy(h, masks)
	return h
}

func TestBoardSchedules(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	items := []store.BoardItem{
		{ID: "a", Widget: "x.a", Cols: 1, Rows: 1},
		{ID: "b", Widget: "x.b", Cols: 1, Rows: 1, Schedule: &store.Schedule{Hours: week(0xFF, 0, 0, 0, 0, 0, 1<<23), WhileOff: store.WhileOffCloseUp}},
		{ID: "c", Widget: "x.c", Cols: 1, Rows: 1, Schedule: &store.Schedule{Hours: week(1), WhileOff: store.WhileOffReplace, ReplaceWith: "a"}},
	}
	board := &store.Schedule{Hours: week(0, 0, 0, 0, 0, store.HoursMask, store.HoursMask)}
	if _, err := db.BoardPut(ctx, "today", items, nil, board); err != nil {
		t.Fatal(err)
	}
	got, err := db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if got.Items[0].Schedule != nil {
		t.Errorf("an unscheduled tile read back with %+v", got.Items[0].Schedule)
	}
	if !reflect.DeepEqual(got.Items[1].Schedule, items[1].Schedule) || !reflect.DeepEqual(got.Items[2].Schedule, items[2].Schedule) {
		t.Errorf("tile schedules read back: %+v, %+v", got.Items[1].Schedule, got.Items[2].Schedule)
	}
	if !reflect.DeepEqual(got.Schedule, board) {
		t.Errorf("board schedule read back: %+v", got.Schedule)
	}

	// Saving again without schedules clears them.
	if _, err := db.BoardPut(ctx, "today", []store.BoardItem{items[0]}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, _ = db.BoardGet(ctx, "today"); got.Schedule != nil {
		t.Errorf("the board kept a schedule: %+v", got.Schedule)
	}
}

// one is a line of one whole, for a showWhen's value.
var one int64 = 1000

// shows is a tile that shows by w.
func shows(id string, w *store.ShowWhen) store.BoardItem {
	return store.BoardItem{ID: id, Widget: "x.y", Cols: 1, Rows: 1, ShowWhen: w}
}

// showWhen is a showWhen on one test, given way to replaceWith, or closing
// up when it is empty.
func showWhen(test string, value *int64, replaceWith string) *store.ShowWhen {
	w := &store.ShowWhen{Ask: store.ShowAsk{Key: "x.count", Window: "week"}, Test: test, ValueMilli: value, WhileOff: store.WhileOffCloseUp}
	if replaceWith != "" {
		w.WhileOff, w.ReplaceWith = store.WhileOffReplace, replaceWith
	}
	return w
}

// A tile's showWhen is kept as it was saved, and saving without it takes it
// away.
func TestBoardShowWhen(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	over := showWhen(store.ShowOver, &one, "b")
	over.Ask = store.ShowAsk{Key: "x.count", Picked: map[string][]string{"which": {"1", "2"}}, PersonID: 7, Window: "month"}
	items := []store.BoardItem{shows("a", over), shows("b", showWhen(store.ShowAttention, nil, "")), shows("c", nil)}
	if _, err := db.BoardPut(ctx, "today", items, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err := db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Items, items) {
		t.Errorf("read back %+v, want %+v", got.Items, items)
	}
	if _, err := db.BoardPut(ctx, "today", []store.BoardItem{shows("a", nil)}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, err = db.BoardGet(ctx, "today"); err != nil || got.Items[0].ShowWhen != nil {
		t.Errorf("saved without one, read back %+v, %v", got.Items, err)
	}
}

func TestBoardSchedulesRefused(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	tile := func(id string, s *store.Schedule) store.BoardItem {
		return store.BoardItem{ID: id, Widget: "x.y", Cols: 1, Rows: 1, Schedule: s}
	}
	replace := func(with string) *store.Schedule {
		return &store.Schedule{Hours: week(1), WhileOff: store.WhileOffReplace, ReplaceWith: with}
	}
	closeUp := func(h []int) *store.Schedule { return &store.Schedule{Hours: h, WhileOff: store.WhileOffCloseUp} }
	cases := map[string]struct {
		board *store.Schedule
		items []store.BoardItem
	}{
		"six days":                     {nil, []store.BoardItem{tile("a", closeUp([]int{1, 1, 1, 1, 1, 1}))}},
		"a mask past 24 bits":          {nil, []store.BoardItem{tile("a", closeUp(week(1<<24)))}},
		"a negative mask":              {nil, []store.BoardItem{tile("a", closeUp(week(-1)))}},
		"no hours on a tile":           {nil, []store.BoardItem{tile("a", closeUp(week()))}},
		"no hours on a board":          {&store.Schedule{Hours: week()}, nil},
		"board with whileOff":          {&store.Schedule{Hours: week(1), WhileOff: store.WhileOffCloseUp}, nil},
		"no whileOff":                  {nil, []store.BoardItem{tile("a", &store.Schedule{Hours: week(1)})}},
		"replace with nobody":          {nil, []store.BoardItem{tile("a", replace(""))}},
		"replace itself":               {nil, []store.BoardItem{tile("a", replace("a"))}},
		"replace a stranger":           {nil, []store.BoardItem{tile("a", replace("zzz"))}},
		"replace each other":           {nil, []store.BoardItem{tile("a", replace("b")), tile("b", replace("a"))}},
		"closeUp with target":          {nil, []store.BoardItem{tile("a", &store.Schedule{Hours: week(1), WhileOff: store.WhileOffCloseUp, ReplaceWith: "b"}), tile("b", nil)}},
		"showWhen over with no value":  {nil, []store.BoardItem{shows("a", showWhen(store.ShowOver, nil, ""))}},
		"showWhen any with a value":    {nil, []store.BoardItem{shows("a", showWhen(store.ShowAny, &one, ""))}},
		"showWhen with no test":        {nil, []store.BoardItem{shows("a", showWhen("", nil, ""))}},
		"showWhen with no whileOff":    {nil, []store.BoardItem{shows("a", &store.ShowWhen{Test: store.ShowAny})}},
		"showWhen replaced by itself":  {nil, []store.BoardItem{shows("a", showWhen(store.ShowAny, nil, "a"))}},
		"showWhen replaced by nothing": {nil, []store.BoardItem{shows("a", showWhen(store.ShowAny, nil, "zzz"))}},
		"showWhen and schedule replace each other": {nil, []store.BoardItem{
			shows("a", showWhen(store.ShowAny, nil, "b")), tile("b", replace("a")),
		}},
		"a circle through both kinds": {nil, []store.BoardItem{
			shows("a", showWhen(store.ShowAny, nil, "b")), tile("b", replace("c")), shows("c", showWhen(store.ShowAny, nil, "a")),
		}},
	}
	for name, c := range cases {
		if _, err := db.BoardPut(ctx, "today", c.items, nil, c.board); !errors.Is(err, store.ErrBadSchedule) {
			t.Errorf("%s: %v, want ErrBadSchedule", name, err)
		}
	}
	if _, err := db.BoardGet(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a refused board was saved: %v", err)
	}
	// One tile standing in for another that is itself replaced is fine.
	chain := []store.BoardItem{tile("a", replace("b")), tile("b", replace("c")), tile("c", nil)}
	if _, err := db.BoardPut(ctx, "today", chain, nil, nil); err != nil {
		t.Errorf("a chain: %v", err)
	}
}
