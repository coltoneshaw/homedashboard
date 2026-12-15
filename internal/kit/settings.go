package kit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Settings reads what a parent has set for a module, over the module's
// defaults. A field nobody has set keeps its default, and so does every
// field when what is stored does not fit the type: a module reads its
// settings on every run, and a value an older build wrote must not stop it.
// The only error is the database's.
//
// The type's own Valid method, when it has one, is the last word on each
// value: it is called on the result and what it returns is used.
func Settings[T any](ctx context.Context, db *store.DB, module string, defaults T) (T, error) {
	raw, err := db.ModuleSettings(ctx, module)
	if err != nil {
		return defaults, fmt.Errorf("kit: settings of %s: %w", module, err)
	}
	set := defaults
	if json.Unmarshal(raw, &set) != nil {
		set = defaults
	}
	if v, ok := any(set).(interface{ Valid() T }); ok {
		set = v.Valid()
	}
	return set, nil
}
