package home_test

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// A module's kind is refused for each thing that makes it no kind.
func TestValidListKind(t *testing.T) {
	t.Parallel()
	good := func() home.ListKind {
		return home.ListKind{
			Key: "garden.plants", Label: "Plants", Fields: []home.ListField{home.ListAmount, home.ListLabel},
			LabelName: "Nursery", Merges: true, Cap: 20, Ticks: true, TidyAfterDays: 7,
		}
	}
	cases := []struct {
		name   string
		module string
		change func(k *home.ListKind)
		want   string
	}{
		{"a good one", "garden", func(*home.ListKind) {}, ""},
		{"the platform's module", "lists", func(k *home.ListKind) { k.Key = "lists.plants" }, "platform's own"},
		{"a key that is no key", "garden", func(k *home.ListKind) { k.Key = "garden" }, "not module.name"},
		{"another module's key", "garden", func(k *home.ListKind) { k.Key = "kitchen.plants" }, "does not start"},
		{"no label", "garden", func(k *home.ListKind) { k.Label = " " }, "no label"},
		{"no cap", "garden", func(k *home.ListKind) { k.Cap = 0 }, "cap"},
		{"a cap too big", "garden", func(k *home.ListKind) { k.Cap = home.MaxListCap + 1 }, "cap"},
		{"tidy before it ticks", "garden", func(k *home.ListKind) { k.TidyAfterDays = -1 }, "tidies"},
		{"a label without a name", "garden", func(k *home.ListKind) { k.LabelName = "" }, "label"},
		{"a name without a label", "garden", func(k *home.ListKind) { k.Fields = []home.ListField{home.ListAmount} }, "label"},
		{"merges without an amount", "garden", func(k *home.ListKind) { k.Fields = []home.ListField{home.ListLabel} }, "merges"},
		{"merges with a price", "garden", func(k *home.ListKind) { k.Fields = append(k.Fields, home.ListPrice) }, "merges and has a price"},
		{"a field twice", "garden", func(k *home.ListKind) { k.Fields = append(k.Fields, home.ListLabel) }, "twice or unknown"},
		{"an unknown field", "garden", func(k *home.ListKind) { k.Fields = append(k.Fields, "colour") }, "twice or unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := good()
			tc.change(&k)
			got := home.ValidListKind(tc.module, &k)
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) {
				t.Fatalf("ValidListKind = %q, want %q", got, tc.want)
			}
		})
	}
}

// Two kinds of one key are refused, a platform kind's key included.
func TestValidListKindsRefusesATwin(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		kinds []home.ListKind
		ok    bool
	}{
		{"none", nil, true},
		{"two of one key", []home.ListKind{{Key: "a.b"}, {Key: "a.b"}}, false},
		{"a platform key", []home.ListKind{{Key: "lists.made"}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := home.ValidListKinds(tc.kinds); (err == nil) != tc.ok {
				t.Fatalf("ValidListKinds = %v, want ok %v", err, tc.ok)
			}
		})
	}
}
