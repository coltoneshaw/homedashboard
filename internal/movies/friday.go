package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	// shelfFriday is the picker's list: the films a Friday pick accepts.
	shelfFriday = "friday"

	eventPicked = ID + ".picked"

	sentenceGone     = "That person is not here any more."
	sentenceNotFor   = "Pick a film that is ready to watch and for the family."
	sentencePersonNo = "That person may not see this film. Pick another."
)

// fridayOn is the Friday a pick is for: today when it is Friday in the
// household's zone, else the next one.
func fridayOn(ctx context.Context, deps home.Deps) (dates.Date, error) {
	local, err := home.LocalNow(ctx, deps)
	if err != nil {
		return dates.Date{}, err
	}
	return local.Today.AddDays((5 - local.Today.Weekday() + 7) % 7), nil
}

// canPick is the one rule for Friday: the film is at home (f.State is read by
// stated), is not for grown-ups, and the viewer's sight lets them see it. The
// shelf lists what passes it and the PUT accepts what passes it.
func canPick(sight kit.Sight, f Film) bool {
	return f.State == stateHome && f.Age != AgeGrownUps && may(sight, f.Age)
}

// fridayPick is the film picked for the coming Friday, 0 when there is none.
// stated marks that film, for a reader who may see it, on every Film it sends.
func (s *Service) fridayPick(ctx context.Context) (int64, error) {
	on, err := fridayOn(ctx, s.deps)
	if err != nil {
		return 0, err
	}
	p, err := getPick(ctx, s.deps.DB, on)
	if errors.Is(err, store.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("movies: read friday pick: %w", err)
	}
	return p.Film, nil
}

// fridayShelf is the films a pick for this reader may be: films at home, in
// the order the home shelf has them, that pass canPick.
func (s *Service) fridayShelf(ctx context.Context) (films []Film, at *time.Time, err error) {
	films, at, err = mirrorShelf(ctx, s.deps.DB, stateHome)
	if err != nil {
		return nil, nil, err
	}
	if films, err = s.stated(ctx, films); err != nil {
		return nil, nil, err
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, nil, err
	}
	out := films[:0]
	for i := range films {
		if canPick(sight, films[i]) {
			out = append(out, films[i])
		}
	}
	return out, at, nil
}

type pick struct {
	On       dates.Date
	Film     int64
	By       *int64
	PickedAt time.Time
}

func scanPick(row store.Row) (pick, error) {
	var p pick
	err := row.Scan(&p.On, &p.Film, &p.By, &p.PickedAt)
	return p, err
}

func getPick(ctx context.Context, q store.Querier, on dates.Date) (pick, error) {
	return store.QueryOne(ctx, q, "get movie friday", scanPick,
		`SELECT friday_on, tmdb_key, person_id, picked_at FROM movie_friday WHERE friday_on = $1`, on)
}

// keepPick makes the film the pick for the Friday, and forgets Fridays gone by.
func keepPick(ctx context.Context, db *store.DB, p pick, today dates.Date) error {
	return db.InTx(ctx, func(tx store.Tx) error {
		if err := store.Exec(ctx, tx, "forget past movie fridays", `DELETE FROM movie_friday WHERE friday_on < $1`, today); err != nil {
			return err
		}
		return store.Exec(ctx, tx, "keep movie friday", `
INSERT INTO movie_friday (friday_on, tmdb_key, person_id, picked_at) VALUES ($1, $2, $3, $4)
ON CONFLICT (friday_on) DO UPDATE SET tmdb_key = EXCLUDED.tmdb_key, person_id = EXCLUDED.person_id,
    picked_at = EXCLUDED.picked_at`, p.On, p.Film, p.By, p.PickedAt)
	})
}

type fridayOutput struct{ Body wire.Friday }

type fridayPut struct{ Body wire.FridayInput }

func registerFriday(s *Service, api huma.API) {
	huma.Register(api, kit.Op("get-movie-friday", http.MethodGet, "/movies/friday", "This Friday's film", "Movies", auth.CapWall,
		kit.Describe("The film picked for the coming Friday: today when it is Friday in the household's zone, else the next one. "+
			"`isPicked` says a pick exists, even when the reader may not see the film (then `film` and `pickedBy` are left out and no "+
			"title is sent). `film` is also left out when the film is no longer at home. `pickedBy` is left out when that person was "+
			"removed or is not active.")), s.friday)
	huma.Register(api, kit.Op("put-movie-friday", http.MethodPut, "/movies/friday", "Pick the Friday film", "Movies", auth.CapWall,
		kit.Tells(eventPicked, ID),
		kit.Describe("Picks the film for the coming Friday, replacing any pick, and answers as the GET does. Anyone at an enrolled "+
			"screen may pick, a bare wall included, naming who is picking in `personId`; a signed-in kid may name only themselves "+
			"(403), and a service token may not (403). 404 for a film the reader may not see or nobody knows. 422 unless the film is "+
			"at home and not for grown-ups, and 422 when the person named may not see it. 409 when the person is not here any more. "+
			"Picking the film that is already picked changes nothing. The film list the picker draws is `GET /movies/films?shelf=friday`.")), s.pickFriday)
}

func (s *Service) fridayAnswer(ctx context.Context, on dates.Date, sight kit.Sight) (wire.Friday, error) {
	out := wire.Friday{On: on.String()}
	p, err := getPick(ctx, s.deps.DB, on)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return out, nil
		}
		return out, err
	}
	f, err := getFilm(ctx, s.deps.DB, p.Film)
	if err != nil {
		return out, err
	}
	stated, err := s.stated(ctx, []Film{f})
	if err != nil {
		return out, err
	}
	f = stated[0]
	if f.State != stateHome {
		return out, nil
	}
	out.IsPicked = true
	if !may(sight, f.Age) {
		return out, nil
	}
	d := toDetail(f)
	out.Film = &d
	if p.By != nil {
		if person, err := s.deps.DB.PersonGet(ctx, *p.By); err == nil && person.Active {
			by := person.ID
			out.PickedBy = &by
		}
	}
	return out, nil
}

func (s *Service) friday(ctx context.Context, _ *struct{}) (*fridayOutput, error) {
	on, err := fridayOn(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.fridayAnswer(ctx, on, sight)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read friday: %w", err))
	}
	return &fridayOutput{Body: out}, nil
}

func (s *Service) pickFriday(ctx context.Context, in *fridayPut) (*fridayOutput, error) {
	fail := func(err error) (*fridayOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if auth.From(ctx).Kind == auth.KindService {
		return fail(home.ErrForbidden)
	}
	if err := kit.ActFor(ctx, in.Body.PersonID); err != nil {
		return fail(err)
	}
	person, err := s.deps.DB.PersonGet(ctx, in.Body.PersonID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return fail(fmt.Errorf("movies: friday: %w", err))
	}
	if err != nil || !person.Active {
		return fail(kit.Refuse(sentenceGone))
	}
	f, err := s.visibleFilm(ctx, in.Body.FilmID)
	if err != nil {
		return fail(err)
	}
	if f, err = s.statedOne(ctx, f); err != nil {
		return fail(err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return fail(err)
	}
	if !canPick(sight, f) {
		return fail(kit.Invalid(sentenceNotFor))
	}
	theirs, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindPIN, Role: person.Role, PersonID: person.ID})
	if err != nil {
		return fail(err)
	}
	if !may(theirs, f.Age) {
		return fail(kit.Invalid(sentencePersonNo))
	}
	on, err := fridayOn(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fail(err)
	}
	if was, err := getPick(ctx, s.deps.DB, on); err == nil && was.Film == f.ID {
		out, err := s.fridayAnswer(ctx, on, sight)
		if err != nil {
			return fail(err)
		}
		return &fridayOutput{Body: out}, nil
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return fail(fmt.Errorf("movies: friday: %w", err))
	}
	by := person.ID
	if err := keepPick(ctx, s.deps.DB, pick{On: on, Film: f.ID, By: &by, PickedAt: s.deps.Clock.Now()}, local.Today); err != nil {
		if errors.Is(err, store.ErrReferenced) {
			// The film or the person went between the checks and the write.
			if _, gone := s.deps.DB.PersonGet(ctx, person.ID); errors.Is(gone, store.ErrNotFound) {
				return fail(kit.Refuse(sentenceGone))
			}
			return fail(fmt.Errorf("movies: film %d: %w", f.ID, store.ErrNotFound))
		}
		return fail(fmt.Errorf("movies: keep friday: %w", err))
	}
	thing := filmsThing
	if f.Age == AgeSevenUp {
		thing = sevenUpThing
	}
	kit.Logs(ctx, kit.LogLine{
		PersonID: person.ID, Kind: "pick", Title: "Picked " + f.Title + " for Friday", Thing: thing,
		Link: &kit.LogLink{Module: ID, Key: strconv.FormatInt(f.ID, 10)},
	})
	out, err := s.fridayAnswer(ctx, on, sight)
	if err != nil {
		return fail(err)
	}
	return &fridayOutput{Body: out}, nil
}
