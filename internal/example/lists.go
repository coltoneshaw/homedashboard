package example

import "github.com/coltoneshaw/homedashboard/internal/home"

// listWishes is the example's kind of list: plants the family would like,
// each with the nursery that sells it. A parent makes a list of it, and the
// module reads and writes it only through kit.Lists (docs/lists.md).
const listWishes = ID + ".wishes"

// ListKinds offers the plants wanted as a kind of list. While the module is
// off, its lists are hidden and their addresses answer 404.
func (s *Service) ListKinds() []home.ListKind {
	return []home.ListKind{{
		Key:           listWishes,
		Label:         "Plants wanted",
		Fields:        []home.ListField{home.ListNote, home.ListLabel},
		LabelName:     "Nursery",
		Cap:           20,
		Ticks:         true,
		TidyAfterDays: 7,
	}}
}

var _ home.Lister = (*Service)(nil)
