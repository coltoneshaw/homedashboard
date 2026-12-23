package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	eventAnswered = ID + ".answered"

	sentenceNoRequest     = "Seerr has no request to answer for this film. A parent opens Seerr."
	sentenceAnswerRefused = "Seerr would not take the answer. A parent checks the connection in Admin."
)

// answers is the one call to Seerr a film's yes or no may be at a time. Two
// parents answering together, or a second tap, wait for the first and then
// find the film already answered. An entry lives only while someone holds or
// waits for it, so the map never grows past the answers in flight.
type answers struct {
	mu    sync.Mutex
	films map[int64]*answering
}

type answering struct {
	hold sync.Mutex
	refs int
}

// lock waits for the film's turn and returns what gives it back.
func (a *answers) lock(film int64) (unlock func()) {
	a.mu.Lock()
	if a.films == nil {
		a.films = map[int64]*answering{}
	}
	f := a.films[film]
	if f == nil {
		f = &answering{}
		a.films[film] = f
	}
	f.refs++
	a.mu.Unlock()
	f.hold.Lock()
	return func() {
		f.hold.Unlock()
		a.mu.Lock()
		defer a.mu.Unlock()
		f.refs--
		if f.refs == 0 {
			delete(a.films, film)
		}
	}
}

// mirrorGuard orders a film's answer against the Sync's swap of the mirror.
// Both write under mu. gen counts answers, and byFilm is the gen of each
// film's last one, so a Sync that began reading Seerr at an earlier gen knows
// which rows it must not put back.
type mirrorGuard struct {
	mu     sync.Mutex
	gen    int64
	byFilm map[int64]int64
}

// answered notes a film as answered now. Call it holding mu.
func (g *mirrorGuard) answered(film int64) {
	g.gen++
	if g.byFilm == nil {
		g.byFilm = map[int64]int64{}
	}
	g.byFilm[film] = g.gen
}

// began is the gen to remember before a Sync reads Seerr.
func (g *mirrorGuard) began() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.gen
}

// since lists the films answered after gen. Call it holding mu.
func (g *mirrorGuard) since(gen int64) []int64 {
	var ids []int64
	for film, at := range g.byFilm {
		if at > gen {
			ids = append(ids, film)
		}
	}
	return ids
}

// forget drops what a swap that began at gen has covered. Call it holding mu.
func (g *mirrorGuard) forget(gen int64) {
	for film, at := range g.byFilm {
		if at <= gen {
			delete(g.byFilm, film)
		}
	}
}

func registerAnswer(s *Service, api huma.API) {
	for _, a := range []struct {
		verb, id, path, summary, does string
	}{
		{
			"approve", "say-yes-to-movie-film", "yes", "Say yes to a film that waits",
			"approves the film's request in Seerr, which starts the download: the film is `coming` with `seerrStatus` `approved`",
		},
		{
			"decline", "say-no-to-movie-film", "no", "Say not this one to a film that waits",
			"declines the film's request in Seerr: the film is `declined` with `seerrStatus` `declined`, and may be asked for again",
		},
	} {
		huma.Register(api, kit.Op(a.id, http.MethodPost, "/movies/films/{id}/"+a.path, a.summary, "Movies", auth.CapParent,
			kit.NeedsPIN(), kit.Tells(eventAnswered, ID, "notices"),
			kit.Describe("For a film that waits for a parent (`state` `waiting`): "+a.does+". The answer is the film as Seerr "+
				"now says it, with no wait for the Sync. No body. It is made with the wall's own Seerr key, not as the user "+
				"the ask was filed as. Only a parent: a kid, a bare wall and a service token are refused (403), and it "+
				"takes a parent's PIN in X-Parent-Pin even from a parent signed in at an enrolled screen, as a key for an "+
				"outside system does (403 `parent_needed` without it). A film that is not waiting answers its state with "+
				"no call to Seerr, and so does one Seerr already answered (approved, declined or gone): the film is read "+
				"again and answered as it really is, not as an error. Two answers at once make one call to Seerr. 409 "+
				"with a sentence when Seerr is not connected, has no request for the film or would not take the answer; "+
				"502 when it did not answer, with nothing changed. The log (Admin, Logs) says who answered.")),
			func(ctx context.Context, in *filmInput) (*askOutput, error) { return s.answer(ctx, in.ID, a.verb) })
	}
}

// answer approves or declines the request a waiting film is asked for with.
func (s *Service) answer(ctx context.Context, id int64, verb string) (*askOutput, error) {
	f, err := s.visibleFilm(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// One at a time per film. What follows reads the film again, so the
	// second of two answers finds the first's.
	defer s.answered.lock(id)()

	f, err = s.statedOne(ctx, f)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if f.State != stateWaiting {
		return &askOutput{Body: toDetail(f)}, nil
	}
	request, err := store.QueryOne(ctx, s.deps.DB, "get waiting movie request", store.Value[int64],
		`SELECT coalesce(seerr_request, 0) FROM movie_seerr_films WHERE tmdb_key = $1 AND state = 'waiting'`, f.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read the request of film %d: %w", f.ID, err))
	}
	if request <= 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceNoRequest))
	}
	conn, err := kit.Connect(ctx, s.deps, SeerrKey)
	if errors.Is(err, outside.ErrNotConfigured) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceNotConnect))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: connect to seerr: %w", err))
	}
	root, err := base(conn)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceNotConnect))
	}

	state, status, gone, ours, err := answerRequest(ctx, conn, root, request, f.ID, verb)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.answerFailed(ctx, f.ID, err))
	}
	if err = s.keepAnswer(ctx, f.ID, request, state, status, gone); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: keep the answer for film %d: %w", f.ID, err))
	}
	if state != stateWaiting {
		s.afterAnswer(ctx, f, verb, ours)
	}
	f, err = s.statedOne(ctx, f)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &askOutput{Body: toDetail(f)}, nil
}

// keepAnswer writes what Seerr said of a film's request, or drops the row
// when the request is gone. It holds the mirror lock and notes the film as
// answered, so that a Sync that read Seerr before this cannot write its older
// read over it (see swapMirror). The lock is held for one statement and
// nothing else is taken or called inside it, so it cannot deadlock, and a
// Sync's swap, the only other holder, is one transaction: neither waits long.
func (s *Service) keepAnswer(ctx context.Context, film, request int64, state, status string, gone bool) error {
	if !gone && state == "" {
		return nil
	}
	s.mirror.mu.Lock()
	defer s.mirror.mu.Unlock()
	var err error
	if gone {
		err = store.Exec(ctx, s.deps.DB, "drop answered movie request",
			`DELETE FROM movie_seerr_films WHERE tmdb_key = $1 AND seerr_request = $2`, film, request)
	} else {
		err = store.Exec(ctx, s.deps.DB, "keep answered movie request",
			`UPDATE movie_seerr_films SET state = $3, seerr_status = $4 WHERE tmdb_key = $1 AND seerr_request = $2`,
			film, request, state, status)
	}
	if err == nil {
		s.mirror.answered(film)
	}
	return err
}

// statedOne is stated for one film.
func (s *Service) statedOne(ctx context.Context, f Film) (Film, error) {
	got, err := s.stated(ctx, []Film{f})
	if err != nil {
		return Film{}, err
	}
	return got[0], nil
}

// answerRequest reads the request, checks it is this film's, and only then
// makes the call. It says what the request now is: state and status as the
// mirror keeps them (empty when Seerr says nothing we know), and gone when
// Seerr has no such request any more or it belongs to another film (the id
// was reused). A request that is not waiting any more, or that answers 409
// or 404 after the read, is read again, not an error; ours says this call
// was the one that answered it.
func answerRequest(ctx context.Context, conn *outside.Conn, root string, request, film int64, verb string) (state, status string, gone, ours bool, err error) {
	state, status, pending, gone, err := readRequest(ctx, conn, root, request, film)
	if err != nil || gone || !pending {
		return state, status, gone, false, err
	}
	req := call(conn, root, "/request/"+strconv.FormatInt(request, 10)+"/"+verb)
	req.Method = http.MethodPost
	var got seerrRequest
	err = conn.JSON(ctx, req, &got)
	switch outside.StatusOf(err) {
	case 0:
		if err != nil {
			return "", "", false, false, err
		}
	case http.StatusConflict, http.StatusNotFound:
		// Seerr also says 404 for an error of its own: the read says whether
		// the request is really gone.
		state, status, _, gone, err = readRequest(ctx, conn, root, request, film)
		return state, status, gone, false, err
	default:
		return "", "", false, false, err
	}
	state, status, ok := stateOfRequest(got)
	if !ok || got.Media.TmdbID != film {
		state, status, _, gone, err = readRequest(ctx, conn, root, request, film)
		return state, status, gone, false, err
	}
	return state, status, false, true, nil
}

// readRequest reads one request as Seerr has it now. A request that is not
// this film's counts as gone: our id for it is stale.
func readRequest(ctx context.Context, conn *outside.Conn, root string, request, film int64) (state, status string, pending, gone bool, err error) {
	var got seerrRequest
	err = conn.JSON(ctx, call(conn, root, "/request/"+strconv.FormatInt(request, 10)), &got)
	if outside.StatusOf(err) == http.StatusNotFound {
		return "", "", false, true, nil
	}
	if err != nil {
		return "", "", false, false, err
	}
	if got.Media.TmdbID != film {
		return "", "", false, true, nil
	}
	state, status, _ = stateOfRequest(got)
	return state, status, got.Status == requestPendingApproval, false, nil
}

// answerFailed gives a failed call to Seerr its answer: a refusal Seerr
// meant (the key cannot manage requests, a bad request) is a sentence, and
// anything else leaves with the 502 or 500 it is.
func (s *Service) answerFailed(ctx context.Context, film int64, err error) error {
	status := outside.StatusOf(err)
	if refusal, _, ok := outside.RefusalOf(err); ok {
		status = refusal
	}
	switch status {
	case http.StatusForbidden, http.StatusUnauthorized, http.StatusBadRequest:
		kit.Log(ctx, s.deps.Log).Warn("movies: seerr would not take an answer", "film", film, "status", status)
		return kit.Refuse(sentenceAnswerRefused)
	}
	return fmt.Errorf("movies: answer seerr's request for film %d: %w", film, refused(err))
}

// afterAnswer clears the film's waiting notice, and says in the log who
// answered when this call did. Neither may fail the answer: Seerr has it by now.
func (s *Service) afterAnswer(ctx context.Context, f Film, verb string, ours bool) {
	log := kit.Log(ctx, s.deps.Log)
	if err := kit.Clear(ctx, s.deps, noticeWaiting, strconv.FormatInt(f.ID, 10)); err != nil {
		log.Warn("movies: could not clear the waiting notice", "film", f.ID, "error", err)
	}
	if !ours {
		// Seerr had it answered already: nothing of ours to say.
		return
	}
	by, _ := kit.Actor(ctx)
	who := "A parent"
	if by != 0 {
		if person, err := s.deps.DB.PersonGet(ctx, by); err == nil {
			who = person.Name
		}
	}
	title, detail := "Said yes to "+f.Title, who+" said yes to "+f.Title+" in Seerr."
	if verb == "decline" {
		title, detail = "Said not this one to "+f.Title, who+" said not this one to "+f.Title+" in Seerr."
	}
	err := kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "answer", Subject: strconv.FormatInt(f.ID, 10), PersonID: by, Title: title, Detail: detail,
	})
	if err != nil {
		log.Warn("movies: could not record an answer", "film", f.ID, "error", err)
	}
}
