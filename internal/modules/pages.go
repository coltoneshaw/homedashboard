package modules

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// pagedDates is every date contributor as connect gathers it: what it
// answers, with each date's page (home.Event.Page) kept only when the
// reader may open it. A tap on a date then never lands on a page that
// answers 404, and a path the reader may not open tells them nothing.
//
// A page is kept when it is one of two kinds, and only these:
//   - a page its module lists (Module.Pages), with no parameter in its
//     path, that GET /modules sends the reader (Module.PagesFor);
//   - a listed page with one ":id" parameter, filled with a whole number
//     ("/people/7" for "/people/:id"), when GET /modules sends the reader
//     that page: the module answers only dates the reader may see, so the
//     thing the number names is already theirs to see;
//   - a made board's page (kit.MadeBoardPage) of a board this module
//     holds, out (not put away), that the reader may open as GET
//     /boards/{key} asks it (Registry.OpensBoard).
//
// Anything else is left out: another module's board, a family board, a
// page with its parameter left in, one filled with anything but a number,
// or a path that is no page at all. The date itself, its title, times and order, is
// the contributor's and is not changed.
type pagedDates struct {
	r     *Registry
	m     *Module
	inner home.DateContributor
}

// paged wraps a module's date contributor so its pages are checked.
func (r *Registry) paged(m *Module, v home.DateContributor) home.DateContributor {
	return pagedDates{r: r, m: m, inner: v}
}

func (p pagedDates) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	out, err := p.inner.Dates(ctx, from, to, viewer)
	if err != nil || !slices.ContainsFunc(out, func(e home.Event) bool { return e.Page != "" }) {
		return out, err
	}
	sight, err := kit.SeesAs(ctx, p.r.deps.DB, viewer)
	if err != nil {
		return nil, fmt.Errorf("modules: %s: dates: %w", p.m.ID, err)
	}
	if err := sight.Prepare(p.r.SightChains()...); err != nil {
		return nil, fmt.Errorf("modules: %s: dates: %w", p.m.ID, err)
	}
	var child int64
	if sight.Child() {
		child = viewer.PersonID
	}
	opened := map[string]bool{}
	for i := range out {
		page := out[i].Page
		if page == "" {
			continue
		}
		ok, seen := opened[page]
		if !seen {
			if ok, err = p.opens(ctx, sight, child, page); err != nil {
				return nil, fmt.Errorf("modules: %s: dates: %w", p.m.ID, err)
			}
			opened[page] = ok
		}
		if !ok {
			out[i].Page = ""
		}
	}
	return out, nil
}

// opens is whether the reader may open a date's page, by the two kinds
// pagedDates keeps.
func (p pagedDates) opens(ctx context.Context, sight kit.Sight, child int64, page string) (bool, error) {
	if key, ok := kit.MadeBoardAt(page); ok {
		b, made, err := p.r.OpensBoard(ctx, sight, child, key)
		switch {
		case errors.Is(err, store.ErrNotFound):
			return false, nil
		case err != nil:
			return false, err
		}
		return made && b.Module == p.m.ID && b.ArchivedAt == nil, nil
	}
	if pattern, ok := p.m.fillsPage(page); ok {
		return slices.Contains(p.m.PagesFor(sight), pattern), nil
	}
	return p.m.listsPage(page) && slices.Contains(p.m.PagesFor(sight), page), nil
}

// fillsPage is the listed page path fills in, when path is that page with
// its one ":id" parameter filled with a whole number above zero.
func (m *Module) fillsPage(path string) (string, bool) {
	i := strings.LastIndex(path, "/")
	if i <= 0 || !wholeNumber(path[i+1:]) {
		return "", false
	}
	pattern := path[:i] + "/:id"
	return pattern, slices.ContainsFunc(m.Pages, func(p Page) bool { return p.Path == pattern })
}

// wholeNumber is whether s is a whole number above zero, with no sign and
// no leading zero.
func wholeNumber(s string) bool {
	if s == "" || s[0] == '0' || len(s) > 18 {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}

// listsPage is whether path is one of the module's pages, as it is written:
// a page with a parameter (":id", "*") is never a date's page.
func (m *Module) listsPage(path string) bool {
	return !strings.ContainsAny(path, ":*?") && slices.ContainsFunc(m.Pages, func(p Page) bool { return p.Path == path })
}
