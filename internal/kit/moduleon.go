package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// ModuleOn says whether the module with this id is switched on. With no
// list to ask (a service built alone in a test) every module is on.
func ModuleOn(ctx context.Context, d home.Deps, id string) (bool, error) {
	if d.Src == nil || d.Src.Modules == nil {
		return true, nil
	}
	on, err := d.Src.Modules.Enabled(ctx, id)
	if err != nil {
		return false, fmt.Errorf("kit: module on: %w", err)
	}
	return on, nil
}
