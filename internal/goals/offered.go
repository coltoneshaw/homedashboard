package goals

import (
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// offer finds what a module offers by its key, from every service's offers.
// It names no module: the key arrives as data, and a goal whose offer is not
// there is the caller's to treat as gone. A service built alone has no
// sources and so no offers.
func (s *Service) offer(key string) (home.GoalOffer, bool) {
	if s.deps.Src == nil {
		return home.GoalOffer{}, false
	}
	offers := s.deps.Src.GoalOffers
	for i := range offers {
		if offers[i].Key == key {
			return offers[i], true
		}
	}
	return home.GoalOffer{}, false
}

// registry is the built-in goal types. A type a module offers is not in it:
// it is looked up with offer, and drawn and worded by its shape's generic
// type.
func (s *Service) registry() *types.Registry {
	return s.types
}
