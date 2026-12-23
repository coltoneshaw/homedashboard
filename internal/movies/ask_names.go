package movies

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// namesFor is how long the names of Seerr's users are trusted by Admin.
const namesFor = 5 * time.Minute

// userNames is the names Admin shows for the picked Seerr users, in memory.
type userNames struct {
	mu    sync.Mutex
	at    time.Time
	names map[string]string
}

// userNamed says the name of the Seerr user a parent picked, for Admin. The
// names are read from Seerr at most once in namesFor, and only when a user is
// picked; when Seerr cannot be asked the last names are used, and with none
// there is no name.
func (s *Service) userNamed(ctx context.Context, value string) (name string, count int, ok bool) {
	if value == "" {
		return "", 0, false
	}
	now := s.deps.Clock.Now()
	s.names.mu.Lock()
	defer s.names.mu.Unlock()
	if s.names.names == nil || now.Sub(s.names.at) >= namesFor {
		if conn, err := kit.Connect(ctx, s.deps, SeerrKey); err == nil {
			if users, err := s.seerrUsers(ctx, conn); err == nil {
				s.names.names = make(map[string]string, len(users))
				for _, u := range users {
					s.names.names[strconv.FormatInt(u.ID, 10)] = u.label()
				}
			}
		}
		s.names.at = now
	}
	name, ok = s.names.names[value]
	return name, 0, ok
}
