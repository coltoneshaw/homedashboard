package projects

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

var _ home.HeldSeer = (*Service)(nil)

// SeenHeld is every project asked that is there: a project's lists follow
// the project's own rule on their chain, so a project adds nothing to it.
func (s *Service) SeenHeld(ctx context.Context, unders []string) ([]string, error) {
	ids := make([]int64, 0, len(unders))
	for _, u := range unders {
		if id, ok := heldProject(u); ok {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	there, err := projectsAmong(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("projects: held lists: %w", err)
	}
	out := make([]string, 0, len(there))
	for _, id := range there {
		out = append(out, projectThing(id))
	}
	return out, nil
}

// HeldForParents is false: a write to a project's list is told as its
// rule says.
func (s *Service) HeldForParents(context.Context, string) (bool, error) { return false, nil }

// heldProject is the project a thing names.
func heldProject(under string) (int64, bool) {
	rest, ok := strings.CutPrefix(under, ID+".")
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	return id, err == nil && id > 0
}
