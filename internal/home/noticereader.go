package home

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// NoticeReaderFor is the one answer to which notices a viewer reads: the
// notice's audience has to include them, and they have to be able to open the
// module it is from (visibility.md, Notices). The list, the counts, the
// dismiss routes and the phones all ask it, so a screen and a phone cannot
// disagree. Without a module list (a test's bare Deps) no module is hidden.
func NoticeReaderFor(ctx context.Context, d Deps, viewer auth.Principal) (store.NoticeReader, error) {
	if d.Src == nil || d.Src.NoticeReader == nil {
		return viewer.NoticeReader(), nil
	}
	r, err := d.Src.NoticeReader(ctx, viewer)
	if err != nil {
		return store.NoticeReader{}, fmt.Errorf("home: notice reader: %w", err)
	}
	return r, nil
}
