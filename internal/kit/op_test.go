package kit_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

func TestOpSaysWhoMayCallAndWhoseItIs(t *testing.T) {
	t.Parallel()
	o := kit.Op("list-things", http.MethodGet, "/things", "Things", "Things", auth.CapWall,
		kit.Status(http.StatusCreated), kit.Describe("More."))
	if need, ok := kit.CapOf(&o); !ok || need != auth.CapWall {
		t.Errorf("capability: %v, %v", need, ok)
	}
	if o.DefaultStatus != http.StatusCreated || len(o.Security) == 0 || o.Tags[0] != "Things" {
		t.Errorf("operation: %+v", o)
	}
	// Nobody has said whose it is until the server registers it.
	if _, said := kit.ModuleOf(&o); said {
		t.Error("a new operation already belongs to something")
	}

	kit.SetModule(&o, "")
	if id, said := kit.ModuleOf(&o); !said || id != "" || o.Extensions["x-module"] != nil {
		t.Errorf("the platform's: %q, %v, %v", id, said, o.Extensions)
	}

	lent := kit.Op("lend", http.MethodPost, "/lend", "Lend", "Things", auth.CapParent, kit.OwnedBy("goals"))
	if id, _ := kit.ModuleOf(&lent); id != "goals" || lent.Extensions["x-module"] != "goals" {
		t.Errorf("owned by goals: %q, %v", id, lent.Extensions)
	}

	open := kit.Op("health", http.MethodGet, "/health", "Health", "System", auth.CapPublic)
	if len(open.Security) != 0 {
		t.Error("a public operation asks for credentials")
	}
	for name := range kit.SecuritySchemes() {
		if name == "" {
			t.Error("a security scheme with no name")
		}
	}
}
