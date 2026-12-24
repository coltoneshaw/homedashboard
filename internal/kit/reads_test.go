package kit_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

func TestReadsMakesAPostARead(t *testing.T) {
	t.Parallel()
	o := kit.Op("find", http.MethodPost, "/things/find", "Find", "Things", auth.CapWall, kit.Reads("it only looks"))
	if !kit.IsReads(&o) || !kit.IsQuiet(&o) || !kit.OnlyReads(&o) {
		t.Fatalf("reads %v, quiet %v, only reads %v", kit.IsReads(&o), kit.IsQuiet(&o), kit.OnlyReads(&o))
	}
	plain := kit.Op("add", http.MethodPost, "/things", "Add", "Things", auth.CapWall, kit.Tells("thing.added", "things"))
	if kit.IsReads(&plain) || kit.OnlyReads(&plain) {
		t.Fatal("a write is a read")
	}
	get := kit.Op("list", http.MethodGet, "/things", "List", "Things", auth.CapWall)
	if !kit.OnlyReads(&get) {
		t.Fatal("a GET is not a read")
	}
}

func TestReadsIsRefusedWhereItCannotBeTrue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		method string
		opts   []func(*huma.Operation)
		want   string
	}{
		{"tells", http.MethodPost, []func(*huma.Operation){kit.Reads("why"), kit.Tells("thing.added", "things")}, "tells"},
		{"tells first", http.MethodPost, []func(*huma.Operation){kit.Tells("thing.added", "things"), kit.Reads("why")}, "tells"},
		{"touches", http.MethodPut, []func(*huma.Operation){kit.Reads("why"), kit.Touches("things")}, "tells"},
		{"a GET", http.MethodGet, []func(*huma.Operation){kit.Reads("why")}, "a read already"},
		{"no reason", http.MethodPost, []func(*huma.Operation){func(o *huma.Operation) { o.Metadata["reads"] = "" }}, "no reason"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, "marked Reads") || !strings.Contains(got, tc.want) {
					t.Fatalf("panic %q, want it to say %q", got, tc.want)
				}
			}()
			kit.Op("x", tc.method, "/x", "X", "X", auth.CapWall, tc.opts...)
		})
	}
}
