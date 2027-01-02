package modules_test

import (
	"context"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

type holds struct{}

func (holds) SeenHeld(context.Context, []string) ([]string, error) { return nil, nil }
func (holds) HeldForParents(context.Context, string) (bool, error) { return true, nil }

// The kit asks a held list's module for its holder by the module's id, so a
// second holder in one module would replace the first in silence. It stops
// the server at start instead.
func TestAModuleHasOneHeldSeer(t *testing.T) {
	t.Parallel()
	defer func() {
		got, _ := recover().(string)
		if !strings.Contains(got, "the held seer of x") {
			t.Errorf("panic: %q, want it to name the held seer", got)
		}
	}()
	modules.Of(home.Deps{}, []modules.Module{{ID: "x", Name: "X", About: "x", Services: []any{holds{}, holds{}}}})
	t.Error("the registry was built")
}
