package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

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

const (
	// lockWait is how long a second answer to a film waits for the first, and
	// callFor how long the one that holds the turn may take, the call to Seerr
	// included. They are separate, so a long wait leaves the call its time.
	lockWait = 5 * time.Second
	callFor  = 20 * time.Second
	// lockPoll is how often a waiting answer asks for the turn again.
	lockPoll = 50 * time.Millisecond
	// answerSlots is how many answers one copy of the server has in flight or
	// waiting at once. Each holds one connection of its own, outside the pool,
	// so a copy never has more than this many extra connections for answers
	// (and the pool is never pinned by a wait). More are refused as busy at once.
	answerSlots = 8

	sentenceAnswerBusy = "Another answer for this film is still going. Try again in a moment."
	// sentenceAnswerUnsure is for a call to Seerr that went out and did not
	// come back: Seerr may have taken the answer. Nothing here is changed; the
	// next read of the request or the next Sync puts the film right.
	sentenceAnswerUnsure = "We could not tell if Seerr took the answer. Check again in a moment."
	// sentenceAnswerUnsaved is for an answer Seerr took and we could not keep.
	sentenceAnswerUnsaved = "Seerr took the answer, but it is not shown here yet. Check again in a moment."
)

// errAnswerSent marks a failure of the call that approves or declines, which
// went out: Seerr may have acted on it.
var errAnswerSent = errors.New("the answer went out to Seerr")

// answering holds the film's turn for the length of fn: one call to Seerr per
// film at a time, on any copy. Two parents answering together, or a second
// tap, wait for the first (up to lockWait) and then find the film already
// answered. A tap that does not get the turn in time is refused as busy, and
// nothing was called.
//
// The turn is a lock by name on a connection opened for it outside the pool
// (Session, as the job leader's lock is), held until fn returns and then
// closed: the pool is never pinned by a wait, however many taps there are, and
// a copy that dies lets go. A copy has at most answerSlots such connections
// at once; the household has a handful of parents, so that is generous.
// fn has callFor, and then its context ends: the lock is given back with the
// connection, so a film is never stuck.
func (s *Service) answering(ctx context.Context, film int64, fn func(context.Context) error) error {
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return kit.Refuse(sentenceAnswerBusy)
	}
	hold, err := s.takeTurn(ctx, film)
	if err != nil {
		return err
	}
	defer hold.Close(context.WithoutCancel(ctx))
	ctx, cancel := context.WithTimeout(ctx, callFor)
	defer cancel()
	return fn(ctx)
}

// takeTurn opens the lock's connection and asks for the film's turn until it
// has it or lockWait is over. Not having it is the busy refusal; not being
// able to ask is an error.
func (s *Service) takeTurn(ctx context.Context, film int64) (*store.Session, error) {
	waitCtx, cancel := context.WithTimeout(ctx, s.turnWait)
	defer cancel()
	sess, err := s.deps.DB.Session(waitCtx, "homedashboard-movies-answer")
	if err != nil {
		if ctx.Err() == nil && waitCtx.Err() != nil {
			return nil, kit.Refuse(sentenceAnswerBusy)
		}
		return nil, fmt.Errorf("movies: open the answer lock of film %d: %w", film, err)
	}
	for {
		got, err := sess.TryLock(waitCtx, store.LockMovieAnswer(film))
		if err == nil && got {
			return sess, nil
		}
		if err != nil && waitCtx.Err() == nil {
			sess.Close(context.WithoutCancel(ctx))
			return nil, fmt.Errorf("movies: lock the answer of film %d: %w", film, err)
		}
		select {
		case <-waitCtx.Done():
			sess.Close(context.WithoutCancel(ctx))
			if ctx.Err() != nil {
				return nil, fmt.Errorf("movies: wait for the answer of film %d: %w", film, ctx.Err())
			}
			return nil, kit.Refuse(sentenceAnswerBusy)
		case <-time.After(lockPoll):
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
				"takes a parent signed in at an enrolled screen, or a parent's PIN in X-Parent-Pin "+
				"(403 `parent_needed` without either). A film that is not waiting answers its state with "+
				"no call to Seerr, and so does one Seerr already answered (approved, declined or gone): the film is read "+
				"again and answered as it really is, not as an error. Two answers at once make one call to Seerr. 409 "+
				"with a sentence when Seerr is not connected, has no request for the film, would not take the answer, "+
				"is busy with another answer for the film (try again), may or may not have taken it (it never answered the call: "+
				"nothing is changed here, and the next read or Sync shows what Seerr has) or took it and it is not kept here yet; "+
				"502 when Seerr did not answer before the call. The log (Admin, Logs) says who answered.")),
			func(ctx context.Context, in *filmInput) (*askOutput, error) { return s.answer(ctx, in.ID, a.verb) })
	}
	huma.Register(api, kit.Op("retry-movie-film", http.MethodPost, "/movies/films/{id}/retry",
		"Ask Seerr again for a film it could not get", "Movies", auth.CapParent,
		kit.NeedsPIN(), kit.Tells(eventAnswered, ID, "notices"),
		kit.Describe("For a film Seerr could not get (`seerrStatus` `failed`, which only a parent is told; "+
			"`canRetry` says so): asks Seerr to try the request again, and clears the film's failed notice. The answer "+
			"is the film as Seerr now says it, with no wait for the Sync: `coming` with `seerrStatus` `approved` "+
			"while Seerr tries. No body. Seerr is asked with the wall's own key. Only a parent, as for an answer "+
			"(403 for a kid, a bare wall or a service token; 403 `parent_needed` without a parent's sign-in or PIN). "+
			"A film that has not failed answers its state with no call to Seerr. 409 with a sentence when Seerr is "+
			"not connected, has no request for the film or would not take it; 429 past 6 a minute for the house; "+
			"502 when Seerr did not answer. The log (Admin, Logs) says who asked.")),
		func(ctx context.Context, in *filmInput) (*askOutput, error) { return s.retry(ctx, in.ID) })
}

// retryPerMinute is how many times the house may ask Seerr again in a
// minute: enough for a parent going down a list, not a loop.
const retryPerMinute = 6

// sentenceRetryLater is what a parent past retryPerMinute reads.
const sentenceRetryLater = "Seerr can be asked again 6 times a minute. Try again in a minute."

// retryState is the house's allowance for asking again, in memory: a
// restart forgets it, which at worst allows a few more.
type retryState struct {
	mu sync.Mutex
	b  bucket
}

// take spends one retry and says whether there was one to spend.
func (r *retryState) take(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.b.fillOver(now, retryPerMinute, time.Minute)
	if r.b.tokens < 1 {
		return false
	}
	r.b.tokens--
	return true
}

// retry asks Seerr to try again a request it could not complete.
func (s *Service) retry(ctx context.Context, id int64) (*askOutput, error) {
	f, err := s.visibleFilm(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if !s.retries.take(s.deps.Clock.Now()) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLater(sentenceRetryLater))
	}
	var out *askOutput
	err = s.answering(ctx, id, func(ctx context.Context) (err error) {
		out, err = s.retryLocked(ctx, f)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// retryLocked is retry while it holds the film's turn.
func (s *Service) retryLocked(ctx context.Context, f Film) (*askOutput, error) {
	f, err := s.statedOne(ctx, f)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if f.SeerrStatus != seerrFailed {
		return &askOutput{Body: toDetail(f)}, nil
	}
	request, err := store.QueryOne(ctx, s.deps.DB, "get failed movie request", store.Value[int64],
		`SELECT coalesce(seerr_request, 0) FROM movie_seerr_films WHERE tmdb_key = $1 AND seerr_status = 'failed'`, f.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: read the failed request of film %d: %w", f.ID, err))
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
	state, status, gone, ours, err := answerRequest(ctx, conn, root, request, f.ID, "retry", requestFailed)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.answerFailed(ctx, f.ID, err))
	}
	if err = s.keepAnswer(ctx, f.ID, request, state, status, gone); err != nil {
		kit.Log(ctx, s.deps.Log).Error("movies: keep the retry for a film", "film", f.ID, "error", err)
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceAnswerUnsaved))
	}
	if gone || status != seerrFailed {
		s.afterRetry(ctx, f, ours)
	}
	f, err = s.statedOne(ctx, f)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &askOutput{Body: toDetail(f)}, nil
}

// afterRetry clears the film's failed notice and, when the retry was ours,
// records who asked.
func (s *Service) afterRetry(ctx context.Context, f Film, ours bool) {
	log := kit.Log(ctx, s.deps.Log)
	if err := kit.Clear(ctx, s.deps, noticeFailed, strconv.FormatInt(f.ID, 10)); err != nil {
		log.Warn("movies: could not clear the failed notice", "film", f.ID, "error", err)
	}
	if !ours {
		return
	}
	by, _ := kit.Actor(ctx)
	who := "A parent"
	if by != 0 {
		if person, err := s.deps.DB.PersonGet(ctx, by); err == nil {
			who = person.Name
		}
	}
	err := kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "retry", Subject: strconv.FormatInt(f.ID, 10), PersonID: by,
		Title: "Asked Seerr again for " + f.Title, Detail: who + " asked Seerr again for " + f.Title + ".",
	})
	if err != nil {
		log.Warn("movies: could not record a retry", "film", f.ID, "error", err)
	}
}

// answer approves or declines the request a waiting film is asked for with.
func (s *Service) answer(ctx context.Context, id int64, verb string) (*askOutput, error) {
	f, err := s.visibleFilm(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// One at a time per film, on every copy. What follows reads the film
	// again, so the second of two answers finds the first's.
	var out *askOutput
	err = s.answering(ctx, id, func(ctx context.Context) (err error) {
		out, err = s.answerLocked(ctx, f, verb)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// answerLocked is answer while it holds the film's turn.
func (s *Service) answerLocked(ctx context.Context, f Film, verb string) (*askOutput, error) {
	f, err := s.statedOne(ctx, f)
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

	state, status, gone, ours, err := answerRequest(ctx, conn, root, request, f.ID, verb, requestPendingApproval)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, s.answerFailed(ctx, f.ID, err))
	}
	if err = s.keepAnswer(ctx, f.ID, request, state, status, gone); err != nil {
		// Seerr has the answer. The log keeps why we could not; the next read
		// of the request or Sync puts our row right.
		kit.Log(ctx, s.deps.Log).Error("movies: keep the answer for a film", "film", f.ID, "error", err)
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceAnswerUnsaved))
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
// when the request is gone, and numbers the answer from movie_answers_seq in
// movie_answered, in one transaction. A Sync that took the sequence's value
// before this number cannot write its older read over the answer (see
// swapMirror). The order is a counter in Postgres, as the in-memory guard's
// was, and no clock: two copies' clocks may differ, a sequence is one.
func (s *Service) keepAnswer(ctx context.Context, film, request int64, state, status string, gone bool) error {
	if !gone && state == "" {
		return nil
	}
	return s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		if gone {
			err = store.Exec(ctx, tx, "drop answered movie request",
				`DELETE FROM movie_seerr_films WHERE tmdb_key = $1 AND seerr_request = $2`, film, request)
		} else {
			// A swap that held the rows first deletes and re-inserts them: this
			// update waited for it, found its row gone and changed nothing. Each
			// statement sees what has committed, so the second one finds the
			// swap's new row and writes the answer on it. Still none: the
			// request is not in the mirror, and there is no row to put right.
			for range 2 {
				var n int
				n, err = store.ExecCount(ctx, tx, "keep answered movie request",
					`UPDATE movie_seerr_films SET state = $3, seerr_status = $4 WHERE tmdb_key = $1 AND seerr_request = $2`,
					film, request, state, status)
				if err != nil || n > 0 {
					break
				}
			}
		}
		if err != nil {
			return err
		}
		return store.Exec(ctx, tx, "number a movie answer",
			`INSERT INTO movie_answered (tmdb_key, number) VALUES ($1, nextval('movie_answers_seq'))
			 ON CONFLICT (tmdb_key) DO UPDATE SET number = EXCLUDED.number`, film)
	})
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
func answerRequest(ctx context.Context, conn *outside.Conn, root string, request, film int64, verb string, wants int) (state, status string, gone, ours bool, err error) {
	state, status, ready, gone, err := readRequest(ctx, conn, root, request, film, wants)
	if err != nil || gone || !ready {
		return state, status, gone, false, err
	}
	req := call(conn, root, "/request/"+strconv.FormatInt(request, 10)+"/"+verb)
	req.Method = http.MethodPost
	var got seerrRequest
	err = conn.JSON(ctx, req, &got)
	switch outside.StatusOf(err) {
	case 0:
		if err != nil {
			return "", "", false, false, fmt.Errorf("%w: %w", errAnswerSent, err)
		}
	case http.StatusConflict, http.StatusNotFound:
		// Seerr also says 404 for an error of its own: the read says whether
		// the request is really gone.
		state, status, _, gone, err = readRequest(ctx, conn, root, request, film, wants)
		return state, status, gone, false, err
	default:
		return "", "", false, false, fmt.Errorf("%w: %w", errAnswerSent, err)
	}
	state, status, ok := stateOfRequest(got)
	if !ok || got.Media.TmdbID != film {
		state, status, _, gone, err = readRequest(ctx, conn, root, request, film, wants)
		return state, status, gone, false, err
	}
	return state, status, false, true, nil
}

// readRequest reads one request as Seerr has it now. A request that is not
// this film's counts as gone: our id for it is stale.
func readRequest(ctx context.Context, conn *outside.Conn, root string, request, film int64, wants int) (state, status string, ready, gone bool, err error) {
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
	return state, status, got.Status == wants, false, nil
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
	if errors.Is(err, errAnswerSent) && status == 0 {
		// The call went out and nothing came back (a timeout, a dropped
		// connection): Seerr may have acted. A status of its own, a 5xx too, is
		// Seerr saying it did not.
		kit.Log(ctx, s.deps.Log).Warn("movies: seerr did not confirm an answer", "film", film, "why", why(err))
		return kit.Refuse(sentenceAnswerUnsure)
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
