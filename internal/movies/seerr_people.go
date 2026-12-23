package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// sentenceNotFamily is what a parent reads for a person who is not in the
// household.
const sentenceNotFamily = "That person is not in the family."

// registerSeerrPeople registers the parents' mapping of Seerr users to
// people.
func registerSeerrPeople(s *Service, api huma.API) {
	huma.Register(api, kit.Op("list-movie-seerr-users", http.MethodGet, "/movies/seerr-users", "Seerr's users and who they are",
		"Movies", auth.CapParent,
		kit.Describe("Seerr's users by name, at most 500, each with the person a parent mapped it to. A request made in "+
			"Seerr by a mapped user shows that person's face (`askedBy` on the film). Names are plain text, never an email "+
			"address. 409 with a sentence when Seerr is not connected; 502 when it did not answer.")), s.seerrUsersList)
	huma.Register(api, kit.Op("map-movie-seerr-user", http.MethodPut, "/movies/seerr-users/{id}", "Say who a Seerr user is",
		"Movies", auth.CapParent, kit.Tells(eventMapped, ID),
		kit.Describe("Maps one of Seerr's users to a person, or clears it with `personId` null. Any Seerr user may be "+
			"mapped, an administrator included: this is about showing a face, not filing. A person may have several "+
			"Seerr users; a Seerr user has one person. 422 when Seerr does not list the user or the person is not in "+
			"the family. A plain parent write: no PIN. A film shows the change on the next read.")), s.seerrUserMap)
}

// eventMapped is told when a mapping changes.
const eventMapped = ID + ".mapped"

type seerrUsersOutput struct{ Body wire.SeerrUsers }

type seerrUserInput struct {
	ID   int64 `path:"id" minimum:"1" maximum:"2147483647" doc:"Seerr's id for the user."`
	Body wire.SeerrUserMap
}

type seerrUserOutput struct{ Body wire.SeerrUser }

// connectSeerr is the connection for a parent's request, with the sentence
// for one that is not set up.
func (s *Service) connectSeerr(ctx context.Context) (*outside.Conn, error) {
	conn, err := kit.Connect(ctx, s.deps, SeerrKey)
	if errors.Is(err, outside.ErrNotConfigured) {
		return nil, kit.Refuse(sentenceNotConnect)
	}
	if err != nil {
		return nil, fmt.Errorf("movies: connect to seerr: %w", err)
	}
	return conn, nil
}

func (s *Service) seerrUsersList(ctx context.Context, _ *struct{}) (*seerrUsersOutput, error) {
	conn, err := s.connectSeerr(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	users, err := s.seerrUsers(ctx, conn)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	mapped, err := seerrMapping(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read the mapping: %w", err))
	}
	out := wire.SeerrUsers{Users: make([]wire.SeerrUser, 0, len(users))}
	for _, u := range users {
		w := wire.SeerrUser{ID: u.ID, Name: u.label()}
		if p, ok := mapped[u.ID]; ok {
			w.PersonID = &p
		}
		out.Users = append(out.Users, w)
	}
	slices.SortStableFunc(out.Users, func(a, b wire.SeerrUser) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return int(a.ID - b.ID)
	})
	return &seerrUsersOutput{Body: out}, nil
}

func (s *Service) seerrUserMap(ctx context.Context, in *seerrUserInput) (*seerrUserOutput, error) {
	conn, err := s.connectSeerr(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	users, err := s.seerrUsers(ctx, conn)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	i := slices.IndexFunc(users, func(u seerrUser) bool { return u.ID == in.ID })
	if i < 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceUnknownUser))
	}
	out := wire.SeerrUser{ID: in.ID, Name: users[i].label()}
	if in.Body.PersonID == nil {
		if err := clearSeerrPerson(ctx, s.deps.DB, in.ID); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: clear a mapping: %w", err))
		}
		return &seerrUserOutput{Body: out}, nil
	}
	person, err := s.deps.DB.PersonGet(ctx, *in.Body.PersonID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && !person.Active) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceNotFamily))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read a person: %w", err))
	}
	if err := mapSeerrPerson(ctx, s.deps.DB, in.ID, person.ID); err != nil {
		// The person went between the check and the write.
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrReferenced, sentenceNotFamily))
	}
	out.PersonID = &person.ID
	return &seerrUserOutput{Body: out}, nil
}
