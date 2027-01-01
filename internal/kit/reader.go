package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The read stamp says which module registered the operation a request is
// for, on every request, reads included. The platform sets it with
// WithReader where it wraps each request, from the same source as the write
// stamp; it is a key of its own, so no write gate reads it, and only NamesOf
// does. A job or a module's start carries none, and NamesOf answers nothing
// there.

type readerKey struct{}

// WithReader stamps ctx with the module whose operation the request is for.
// Only the platform calls it, in internal/httpapi, once per request
// (TestOnlyTheHTTPAPIStampsAModule). The platform's own operations carry
// "platform", which manages no list kind.
func WithReader(ctx context.Context, module string) context.Context {
	return context.WithValue(ctx, readerKey{}, module)
}

// reader is the module on the read stamp, or "" without one.
func reader(ctx context.Context) string {
	m, _ := ctx.Value(readerKey{}).(string)
	return m
}

// NamesOf is the name of each list in ids whose kind is ModuleManaged by the
// module the request is for, and on: any other id (another module's list, a
// family list, one not there) is left out without a word, and so is every id
// outside a request. It reads names only, in one query, and says nothing of
// who may see a list: a module calls it after its own sight check on the
// thing that holds the lists.
func (k ListsKit) NamesOf(ctx context.Context, q store.Querier, ids []int64) (map[int64]string, error) {
	module := reader(ctx)
	if module == "" || len(ids) == 0 || k.d.Src == nil {
		return map[int64]string{}, nil
	}
	var kinds []string
	for i := range k.d.Src.ListKinds {
		kind := &k.d.Src.ListKinds[i]
		if !kind.ModuleManaged || kind.Module != module {
			continue
		}
		if _, on, err := k.kind(ctx, kind.Key); err != nil {
			return nil, err
		} else if on {
			kinds = append(kinds, kind.Key)
		}
	}
	if len(kinds) == 0 {
		return map[int64]string{}, nil
	}
	names, err := store.ListNamesOfKinds(ctx, q, kinds, ids)
	if err != nil {
		return nil, fmt.Errorf("kit: list names: %w", err)
	}
	return names, nil
}
