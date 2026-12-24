package httpapi

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// In these tests a widget whose name starts with "p" is one the reader may
// not see.
func seesTest(widget string) bool { return !strings.HasPrefix(widget, "x.p") }

func week() []int { return []int{1, 1, 1, 1, 1, 1, 1} }

func replaceBy(id string) *store.Schedule {
	return &store.Schedule{Hours: week(), WhileOff: store.WhileOffReplace, ReplaceWith: id}
}

func closeUp() *store.Schedule {
	return &store.Schedule{Hours: week(), WhileOff: store.WhileOffCloseUp}
}

// shown and hidden make a tile the reader sees and one they do not.
func shown(id string, s *store.Schedule) store.BoardItem {
	return store.BoardItem{ID: id, Widget: "x.s" + id, Cols: 1, Rows: 1, Schedule: s}
}

func hidden(id string, s *store.Schedule) store.BoardItem {
	return store.BoardItem{ID: id, Widget: "x.p" + id, Cols: 2, Rows: 1, Settings: []byte(`{"from":"` + id + `"}`), Schedule: s}
}

// A person's write never takes off, changes or reorders a tile they were not
// sent: for every stored board and every edit, the hidden tiles come back
// byte for byte, in their stored order, the rest is exactly what was sent
// (as the reader will next read it), and the store takes the result.
func TestAWriteKeepsWhatTheWriterWasNotSent(t *testing.T) {
	t.Parallel()
	boards := map[string][]store.BoardItem{
		"hidden first":   {hidden("h1", nil), shown("a", nil), shown("b", nil)},
		"hidden last":    {shown("a", nil), shown("b", nil), hidden("h1", nil)},
		"hidden between": {shown("a", nil), hidden("h1", nil), shown("b", nil), hidden("h2", nil), shown("c", nil)},
		"only hidden":    {hidden("h1", nil), hidden("h2", nil)},
		"hidden gives way to hidden": {
			shown("a", nil), hidden("h1", replaceBy("h2")), hidden("h2", nil), shown("b", nil),
		},
		"hidden gives way to a shown tile kept": {
			hidden("h1", replaceBy("keep")), shown("keep", nil), shown("b", nil),
		},
		"a shown tile gives way to hidden": {
			shown("a", replaceBy("h1")), hidden("h1", nil), shown("b", nil),
		},
		"hidden with a schedule of its own": {
			shown("a", nil), hidden("h1", closeUp()), shown("b", nil),
		},
	}
	// Each edit is what the reader sends, given what they were sent.
	edits := map[string]func(sent []store.BoardItem) []store.BoardItem{
		"unchanged": func(sent []store.BoardItem) []store.BoardItem { return sent },
		"reversed": func(sent []store.BoardItem) []store.BoardItem {
			out := slices.Clone(sent)
			slices.Reverse(out)
			return out
		},
		"everything but kept removed": func(sent []store.BoardItem) []store.BoardItem {
			return slices.DeleteFunc(slices.Clone(sent), func(it store.BoardItem) bool { return it.ID != "keep" })
		},
		"all removed": func([]store.BoardItem) []store.BoardItem { return nil },
		"one added at the front": func(sent []store.BoardItem) []store.BoardItem {
			return append([]store.BoardItem{shown("new", nil)}, sent...)
		},
		"one added at the end": func(sent []store.BoardItem) []store.BoardItem {
			return append(slices.Clone(sent), shown("new", nil))
		},
		"the first resized": func(sent []store.BoardItem) []store.BoardItem {
			out := slices.Clone(sent)
			if len(out) > 0 {
				out[0].Cols = 3
			}
			return out
		},
		"one added with a hidden tile's id": func(sent []store.BoardItem) []store.BoardItem {
			return append(slices.Clone(sent), shown("h1", nil), shown("x", replaceBy("h1")))
		},
		"one added with every hidden id": func(sent []store.BoardItem) []store.BoardItem {
			return append(slices.Clone(sent), shown("h1", nil), shown("h2", nil), shown("h1-2", nil))
		},
		"the first now gives way to the last": func(sent []store.BoardItem) []store.BoardItem {
			out := slices.Clone(sent)
			if len(out) > 1 {
				out[0].Schedule = replaceBy(out[len(out)-1].ID)
			}
			return out
		},
	}
	for boardName, stored := range boards {
		for editName, edit := range edits {
			t.Run(boardName+"/"+editName, func(t *testing.T) {
				t.Parallel()
				b := store.Board{Key: "me.1", Items: stored}
				view, _ := boardView(b, seesTest)
				sent := edit(cloneItems(view.Items))
				got := mergeHidden(&b, cloneItems(sent), seesTest)

				ids := map[string]bool{}
				for _, it := range got {
					if ids[it.ID] {
						t.Fatalf("%s is on the board twice: %v", it.ID, got)
					}
					ids[it.ID] = true
				}
				if err := store.ValidateSchedules(nil, got); err != nil {
					t.Fatalf("the store would refuse it: %v", err)
				}

				// The hidden tiles, byte for byte and in their stored order.
				// The one change allowed is a hidden tile that gave way to a
				// tile the writer took off: it closes up.
				var wantHidden, gotHidden []store.BoardItem
				for _, it := range stored {
					if !seesTest(it.Widget) {
						if s := it.Schedule; s != nil && s.ReplaceWith != "" && !ids[s.ReplaceWith] {
							it.Schedule = closeUp()
						}
						wantHidden = append(wantHidden, it)
					}
				}
				for _, it := range got {
					if !seesTest(it.Widget) {
						gotHidden = append(gotHidden, it)
					}
				}
				if !reflect.DeepEqual(gotHidden, wantHidden) {
					t.Errorf("hidden tiles\n got  %+v\n want %+v", gotHidden, wantHidden)
				}

				// What the writer reads next is what they sent, with a tile
				// that took a hidden tile's id under a fresh one.
				next, _ := boardView(store.Board{Key: "me.1", Items: got}, seesTest)
				if len(next.Items) != len(sent) {
					t.Fatalf("they read %d tiles after sending %d", len(next.Items), len(sent))
				}
				for i, it := range next.Items {
					want := sent[i]
					if want.ID != it.ID && !strings.HasPrefix(it.ID, want.ID+"-") {
						t.Errorf("tile %d is %s, sent as %s", i, it.ID, want.ID)
					}
					want.ID = it.ID
					if want.Schedule != nil && it.Schedule != nil && want.Schedule.ReplaceWith != it.Schedule.ReplaceWith {
						want.Schedule = it.Schedule
					}
					if !reflect.DeepEqual(it, want) {
						t.Errorf("tile %d reads %+v, sent %+v", i, it, want)
					}
				}

				// A parent reads every hidden tile afterwards.
				for _, it := range wantHidden {
					if !slices.ContainsFunc(got, func(each store.BoardItem) bool { return each.ID == it.ID }) {
						t.Errorf("a parent no longer has %s", it.ID)
					}
				}
			})
		}
	}
}

// A shown tile set to give way to a hidden one is sent closing up, and when
// the writer sends it back as it was sent it keeps giving way to that tile.
func TestATileGivingWayToAHiddenOneKeepsDoingSo(t *testing.T) {
	t.Parallel()
	b := store.Board{Key: "me.1", Items: []store.BoardItem{shown("a", replaceBy("h1")), hidden("h1", nil)}}
	view, arranged := boardView(b, seesTest)
	if !arranged || len(view.Items) != 1 || !reflect.DeepEqual(view.Items[0].Schedule, closeUp()) {
		t.Fatalf("view %+v", view)
	}
	got := mergeHidden(&b, cloneItems(view.Items), seesTest)
	if !reflect.DeepEqual(got, b.Items) {
		t.Errorf("got %+v, want the stored board %+v", got, b.Items)
	}
}

// Putting a board back keeps only the tiles the writer was not sent, which
// read to them as no arrangement; with none, the board is forgotten.
func TestPuttingBackKeepsWhatTheWriterWasNotSent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		stored []store.BoardItem
		want   []store.BoardItem
	}{
		{"nothing hidden", []store.BoardItem{shown("a", nil)}, nil},
		{
			"hidden kept in order",
			[]store.BoardItem{hidden("h1", nil), shown("a", nil), hidden("h2", replaceBy("h1"))},
			[]store.BoardItem{hidden("h1", nil), hidden("h2", replaceBy("h1"))},
		},
		{
			"a replacement that goes closes up",
			[]store.BoardItem{hidden("h1", replaceBy("a")), shown("a", nil)},
			[]store.BoardItem{hidden("h1", closeUp())},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			kept := keptForDelete(store.Board{Items: tc.stored}, seesTest)
			if tc.want == nil {
				if kept != nil {
					t.Errorf("kept %+v, want the board forgotten", kept)
				}
				return
			}
			if kept == nil || !reflect.DeepEqual(kept.Items, tc.want) {
				t.Fatalf("kept %+v, want %+v", kept, tc.want)
			}
			if _, arranged := boardView(*kept, seesTest); arranged {
				t.Error("what was kept reads to the writer as an arrangement")
			}
		})
	}
}

func cloneItems(items []store.BoardItem) []store.BoardItem {
	out := make([]store.BoardItem, len(items))
	for i, it := range items {
		if it.Schedule != nil {
			s := *it.Schedule
			s.Hours = slices.Clone(s.Hours)
			it.Schedule = &s
		}
		it.Settings = slices.Clone(it.Settings)
		out[i] = it
	}
	return out
}
