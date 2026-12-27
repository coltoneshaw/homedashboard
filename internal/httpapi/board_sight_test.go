package httpapi

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// In these tests a widget whose name starts with "p" is one the reader may
// not see, and a number whose key starts with "p" one they may not read.
func hidesTest(it store.BoardItem) bool {
	return strings.HasPrefix(it.Widget, "x.p") || it.ShowWhen != nil && strings.HasPrefix(it.ShowWhen.Ask.Key, "p.")
}

// showBy is a showWhen on the number key that closes up, or gives way to
// replaceWith when that is set.
func showBy(key, replaceWith string) *store.ShowWhen {
	w := &store.ShowWhen{Ask: store.ShowAsk{Key: key, Window: "week"}, Test: store.ShowAny, WhileOff: store.WhileOffCloseUp}
	if replaceWith != "" {
		w.WhileOff, w.ReplaceWith = store.WhileOffReplace, replaceWith
	}
	return w
}

// shownBy is a tile the reader sees that shows by w; unread one whose
// widget they see but whose number they may not read.
func shownBy(id string, w *store.ShowWhen) store.BoardItem {
	it := shown(id, nil)
	it.ShowWhen = w
	return it
}

func unread(id string, replaceWith string) store.BoardItem {
	it := store.BoardItem{ID: id, Widget: "x.u" + id, Cols: 2, Rows: 2, Settings: []byte(`{"u":"` + id + `"}`)}
	it.ShowWhen = showBy("p.count", replaceWith)
	return it
}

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
		"a number they may not read": {
			shown("a", nil), unread("h1", ""), shownBy("b", showBy("x.count", "")),
		},
		"a number they may not read gives way to a shown tile kept": {
			unread("h1", "keep"), shown("keep", nil), shown("b", nil),
		},
		"a number they may not read gives way to hidden": {
			shown("a", nil), unread("h1", "h2"), hidden("h2", nil),
		},
		"a shown tile gives way by its number to hidden": {
			shownBy("a", showBy("x.count", "h1")), unread("h1", ""), shown("b", nil),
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
				view, _ := boardView(b, hidesTest)
				sent := edit(cloneItems(view.Items))
				got := mergeHidden(&b, cloneItems(sent), hidesTest)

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

				// The hidden tiles, in their stored order. Each is byte for
				// byte what was stored, but for two changes only a parent
				// can see: a hidden tile whose id the writer sent takes a
				// fresh one (and what gave way to it follows), and one that
				// gave way to a tile the writer took off closes up.
				sentIDs := map[string]bool{}
				for _, it := range sent {
					sentIDs[it.ID] = true
				}
				var wantHidden, gotHidden []store.BoardItem
				hiddenStored := map[string]bool{}
				for _, it := range stored {
					if hidesTest(it) {
						wantHidden = append(wantHidden, it)
						hiddenStored[it.ID] = true
					}
				}
				for _, it := range got {
					if hidesTest(it) {
						gotHidden = append(gotHidden, it)
					}
				}
				if len(gotHidden) != len(wantHidden) {
					t.Fatalf("hidden tiles\n got  %+v\n want %+v", gotHidden, wantHidden)
				}
				renamed := map[string]string{}
				for i, it := range wantHidden {
					switch got := gotHidden[i].ID; {
					case !sentIDs[it.ID] && got != it.ID:
						t.Errorf("hidden %s came back as %s", it.ID, got)
					case sentIDs[it.ID] && (got == it.ID || sentIDs[got]):
						t.Errorf("hidden %s kept the id the writer sent: %s", it.ID, got)
					case sentIDs[it.ID]:
						renamed[it.ID] = got
					}
				}
				for i, it := range wantHidden {
					it.ID = gotHidden[i].ID
					if s := it.Schedule; s != nil && s.ReplaceWith != "" {
						switch {
						case renamed[s.ReplaceWith] != "":
							it.Schedule = replaceBy(renamed[s.ReplaceWith])
						case hiddenStored[s.ReplaceWith] || ids[s.ReplaceWith]:
						default:
							it.Schedule = closeUp()
						}
					}
					if w := it.ShowWhen; w != nil && w.ReplaceWith != "" {
						switch {
						case renamed[w.ReplaceWith] != "":
							it.ShowWhen = showBy(w.Ask.Key, renamed[w.ReplaceWith])
						case hiddenStored[w.ReplaceWith] || ids[w.ReplaceWith]:
						default:
							it.ShowWhen = showBy(w.Ask.Key, "")
						}
					}
					if !reflect.DeepEqual(gotHidden[i], it) {
						t.Errorf("hidden tile %d\n got  %+v\n want %+v", i, gotHidden[i], it)
					}
				}

				// What the writer reads next is exactly what they sent.
				next, _ := boardView(store.Board{Key: "me.1", Items: got}, hidesTest)
				if !reflect.DeepEqual(next.Items, sent) && (len(next.Items) > 0 || len(sent) > 0) {
					t.Errorf("they read\n %+v\nafter sending\n %+v", next.Items, sent)
				}
			})
		}
	}
}

// A shown tile set to give way to a hidden one is sent with no schedule, as
// a tile that never had one, and when the writer sends it back as it was
// sent it keeps giving way to that tile.
func TestATileGivingWayToAHiddenOneKeepsDoingSo(t *testing.T) {
	t.Parallel()
	b := store.Board{Key: "me.1", Items: []store.BoardItem{shown("a", replaceBy("h1")), hidden("h1", nil)}}
	view, arranged := boardView(b, hidesTest)
	if !arranged || len(view.Items) != 1 || view.Items[0].Schedule != nil {
		t.Fatalf("view %+v", view)
	}
	got := mergeHidden(&b, cloneItems(view.Items), hidesTest)
	if !reflect.DeepEqual(got, b.Items) {
		t.Errorf("got %+v, want the stored board %+v", got, b.Items)
	}
}

// A tile that shows by a number and gives way to a tile left out is sent
// closing up instead, as on a board where that tile never was; sent back
// so, it keeps giving way. Sent back changed, it is kept as sent.
func TestAShowWhenGivingWayToAHiddenOneKeepsDoingSo(t *testing.T) {
	t.Parallel()
	b := store.Board{Key: "me.1", Items: []store.BoardItem{shownBy("a", showBy("x.count", "h1")), unread("h1", "")}}
	view, arranged := boardView(b, hidesTest)
	if !arranged || len(view.Items) != 1 || !reflect.DeepEqual(view.Items[0].ShowWhen, showBy("x.count", "")) {
		t.Fatalf("view %+v", view)
	}
	if got := mergeHidden(&b, cloneItems(view.Items), hidesTest); !reflect.DeepEqual(got, b.Items) {
		t.Errorf("got %+v, want the stored board %+v", got, b.Items)
	}
	changed := cloneItems(view.Items)
	changed[0].ShowWhen = showBy("x.other", "")
	want := []store.BoardItem{changed[0], b.Items[1]}
	if got := mergeHidden(&b, cloneItems(changed), hidesTest); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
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
		// gone is a board that already reads to the writer as nobody's
		// arrangement: not found, as one nobody arranged.
		gone bool
	}{
		{name: "nothing hidden", stored: []store.BoardItem{shown("a", nil)}},
		{
			name:   "hidden kept in order",
			stored: []store.BoardItem{hidden("h1", nil), shown("a", nil), hidden("h2", replaceBy("h1"))},
			want:   []store.BoardItem{hidden("h1", nil), hidden("h2", replaceBy("h1"))},
		},
		{
			name:   "a replacement that goes closes up",
			stored: []store.BoardItem{hidden("h1", replaceBy("a")), shown("a", nil)},
			want:   []store.BoardItem{hidden("h1", closeUp())},
		},
		{
			name:   "a number they may not read stays and closes up",
			stored: []store.BoardItem{unread("h1", "a"), shown("a", nil)},
			want:   []store.BoardItem{unread("h1", "")},
		},
		{name: "only hidden", stored: []store.BoardItem{hidden("h1", nil), hidden("h2", nil)}, gone: true},
		{name: "no tiles at all", stored: []store.BoardItem{}, gone: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			kept, err := keptForDelete(store.Board{Items: tc.stored}, hidesTest, false)
			if parentKept, err := keptForDelete(store.Board{Items: tc.stored}, hidesTest, true); parentKept != nil || err != nil {
				t.Errorf("a parent's put back kept %+v, %v", parentKept, err)
			}
			if tc.gone {
				if !errors.Is(err, store.ErrNotFound) {
					t.Errorf("kept %+v, %v; want not found", kept, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == nil {
				if kept != nil {
					t.Errorf("kept %+v, want the board forgotten", kept)
				}
				return
			}
			if kept == nil || !reflect.DeepEqual(kept.Items, tc.want) {
				t.Fatalf("kept %+v, want %+v", kept, tc.want)
			}
			if _, arranged := boardView(*kept, hidesTest); arranged {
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
		if it.ShowWhen != nil {
			w := *it.ShowWhen
			it.ShowWhen = &w
		}
		it.Settings = slices.Clone(it.Settings)
		out[i] = it
	}
	return out
}
