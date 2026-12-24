package httpapi

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The flags the wire sends for a field are what the server does with it:
// isAddress is the rule that a change clears the typed keys and asks the
// PIN, isPickedAlone is the rule that refuses it beside a key or a new
// address, and isLink is what the module declared.
func TestFieldFlagsAgreeWithWhatTheServerDoes(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	// A module that starts off lists no integration until it is on.
	for id := range w.Server.home.Src.StartsOff {
		if err := w.Server.mods.Switch(t.Context(), id, true); err != nil {
			t.Fatal(err)
		}
	}
	list := getIntegrations(t, w)
	declared := w.Server.home.Src.Integrations
	checked := 0
	for i := range declared {
		in := &declared[i]
		var sent *wire.Integration
		for n := range list {
			if list[n].Key == in.Key {
				sent = &list[n]
			}
		}
		if sent == nil || len(sent.Fields) != len(in.Fields) {
			t.Fatalf("%s: the wire has %v fields, declared %d", in.Key, sent, len(in.Fields))
		}
		for n := range in.Fields {
			field, got := in.Fields[n], sent.Fields[n]
			// Only this field has a new value.
			after := map[string]string{field.Key: "https://x.test"}
			if moved := addressMoved(in, nil, after); moved != got.IsAddress {
				t.Errorf("%s.%s: moving it is %v, the wire says isAddress %v", in.Key, field.Key, moved, got.IsAddress)
			}
			// With a key in the same save, the refusal applies to the field the wire names.
			err := w.Server.validFields(t.Context(), in, nil, after, true)
			if (err != nil) != got.IsPickedAlone {
				t.Errorf("%s.%s: refused beside a key is %v, the wire says isPickedAlone %v", in.Key, field.Key, err != nil, got.IsPickedAlone)
			}
			if got.IsLink != field.Link {
				t.Errorf("%s.%s: isLink %v, declared %v", in.Key, field.Key, got.IsLink, field.Link)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no field was checked")
	}
}
