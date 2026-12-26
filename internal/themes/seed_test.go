package themes_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/themes"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A fresh seed leaves a theme a parent made, copied from a preset, so the
// themes page shows one beside the presets.
func TestTheSeedLeavesACustomTheme(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/themes", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, th := range apitest.Decode[wire.Themes](t, resp).Themes {
		if th.IsCustom && th.Name == themes.SeededCustom && th.CopiedFrom == "christmas" {
			return
		}
	}
	t.Fatalf("no custom theme %q copied from christmas after a seed", themes.SeededCustom)
}
