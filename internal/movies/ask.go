package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The two Seerr users an ask is filed as, which a parent picks in Admin, and
// the limits on asking.
const (
	// fieldRequestUser is the Seerr user a grown-up's ask is filed as, and
	// fieldKidsRequestUser the one a kid's (or a bare wall's) is: Seerr sorts
	// a film by who requested it, so the owner can send kids' films elsewhere.
	fieldRequestUser     = "request_user_id"
	fieldKidsRequestUser = "kids_request_user_id"

	// askPerPerson is how many films one person (or one bare wall) may ask
	// for in an hour, and askPerHouse how many the house may. Each is a token
	// bucket that holds that many and refills evenly over the hour, so a
	// burst is allowed and a flood is not.
	askPerPerson  = 5
	askPerHouse   = 15
	askWindow     = time.Hour
	askRemembered = 256

	// userPages bounds the list of Seerr's users: at most 500.
	userPages = 5

	eventAsked = ID + ".asked"
	// noticeWaiting is raised, for parents, for a film asked for at the wall
	// that waits for approval in Seerr.
	noticeWaiting = ID + ".waiting"
	// noticeSelfApproved is raised, for parents, when Seerr approved an ask
	// that was expected to wait: the request user was given rights in Seerr
	// after it was picked. Its subject is the film, so a parent who dismissed
	// it for one film is still told about the next.
	noticeSelfApproved = ID + ".selfApproved"
)

// The sentences a screen shows.
const (
	sentenceNotSetUp     = "Asking is not set up. A parent sets it up in Admin."
	sentenceNotConnect   = "Seerr is not connected. A parent connects it in Admin."
	sentenceRefused      = "Seerr would not take the ask. A parent checks it in Admin."
	sentencePerson       = "You can ask for 5 films an hour. Try again in a few minutes."
	sentenceHouse        = "The house can ask for 15 films an hour. Try again in a few minutes."
	sentenceUnknownUser  = "That user is not in Seerr. Pick one from the list."
	sentenceSelfApproved = "Seerr approved an ask on its own. Check who files asks in Admin."
	sentenceApprovesOwn  = "That Seerr user approves its own requests. Pick one whose requests wait."
)

// errSelfApproved is what the log says of an ask Seerr approved at once.
var errSelfApproved = errors.New("movies: seerr approved an ask that should wait")

// bucket is a token bucket on the platform's clock.
type bucket struct {
	tokens float64
	at     time.Time
}

// fill tops the bucket up to size for the time that passed, refilling
// over askWindow.
func (b *bucket) fill(now time.Time, size float64) { b.fillOver(now, size, askWindow) }

// fillOver tops the bucket up to size for the time that passed, refilling
// evenly over window.
func (b *bucket) fillOver(now time.Time, size float64, window time.Duration) {
	if b.at.IsZero() {
		b.tokens = size
	} else if now.After(b.at) {
		b.tokens = min(size, b.tokens+float64(now.Sub(b.at))/float64(window)*size)
	}
	b.at = now
}

// askState is the allowance asking keeps, in memory: a restart forgets it,
// which at worst allows a few more asks.
type askState struct {
	mu     sync.Mutex
	house  bucket
	people map[string]*bucket
}

// take spends one ask from the person's bucket and the house's, and says
// which is empty when one is. A refusal spends nothing.
func (a *askState) take(now time.Time, person string) (sentence string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.house.fill(now, askPerHouse)
	if a.people == nil {
		a.people = map[string]*bucket{}
	}
	if len(a.people) >= askRemembered {
		for k, b := range a.people {
			b.fill(now, askPerPerson)
			if b.tokens >= askPerPerson {
				delete(a.people, k)
			}
		}
	}
	b := a.people[person]
	if b == nil {
		b = &bucket{}
		a.people[person] = b
	}
	b.fill(now, askPerPerson)
	switch {
	case b.tokens < 1:
		return sentencePerson
	case a.house.tokens < 1:
		return sentenceHouse
	}
	b.tokens--
	a.house.tokens--
	return ""
}

// seerrUser is a user of Seerr as the picker needs it. Nothing else of one
// is kept: never an email, never an avatar.
type seerrUser struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"displayName"`
	Username    string `json:"username"`
	Permissions int64  `json:"permissions"`
}

// Seerr's permissions (server/lib/permissions.ts) that approve a plain movie
// request at once: administrator, manage requests, auto approve and auto
// approve movies. The 4K and TV approvals do not apply to a plain movie
// request, which is all an ask files.
const (
	seerrAdmin           = 2
	seerrManageRequests  = 16
	seerrAutoApprove     = 128
	seerrAutoApproveFilm = 256
)

// approvesOwn is whether a request filed as the user is approved without a
// parent, so the user cannot be picked.
func (u seerrUser) approvesOwn() bool {
	return u.Permissions&(seerrAdmin|seerrManageRequests|seerrAutoApprove|seerrAutoApproveFilm) != 0
}

// label is what a parent reads for the user: the display name, else the user
// name, as plain text and never an address; else the number.
func (u seerrUser) label() string {
	for _, n := range []string{u.DisplayName, u.Username} {
		n = kit.PlainTextMax(n, 100)
		if n != "" && textOK(n) && !strings.Contains(n, "@") {
			return n
		}
	}
	return "User " + strconv.FormatInt(u.ID, 10)
}

// seerrUsers reads Seerr's users, up to userPages pages.
func (s *Service) seerrUsers(ctx context.Context, conn *outside.Conn) ([]seerrUser, error) {
	root, err := base(conn)
	if err != nil {
		return nil, err
	}
	var out []seerrUser
	for page := range userPages {
		var p struct {
			PageInfo struct {
				Pages int `json:"pages"`
			} `json:"pageInfo"`
			Results []seerrUser `json:"results"`
		}
		path := fmt.Sprintf("/user?take=%d&skip=%d", pageSize, page*pageSize)
		if err := conn.JSON(ctx, call(conn, root, path), &p); err != nil {
			return nil, fmt.Errorf("movies: read seerr's users: %w", refused(err))
		}
		for _, u := range p.Results {
			if u.ID > 0 && u.ID <= 2147483647 {
				out = append(out, u)
			}
		}
		if page+1 >= p.PageInfo.Pages {
			break
		}
	}
	return out, nil
}

// userChoices is the list a parent picks a request user from: Seerr's plain
// users by name. One who approves its own requests is left out.
func (s *Service) userChoices(ctx context.Context, conn *outside.Conn) ([]home.Choice, error) {
	users, err := s.seerrUsers(ctx, conn)
	if err != nil {
		return nil, err
	}
	var out []home.Choice
	for _, u := range users {
		if !u.approvesOwn() {
			out = append(out, home.Choice{Value: strconv.FormatInt(u.ID, 10), Label: u.label()})
		}
	}
	slices.SortStableFunc(out, func(a, b home.Choice) int {
		if c := strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)); c != 0 {
			return c
		}
		return strings.Compare(a.Value, b.Value)
	})
	return out, nil
}

// validUser is what a parent may pick: one of Seerr's users, who does not
// approve its own requests. Anything else is not stored.
func (s *Service) validUser(ctx context.Context, conn *outside.Conn, value string) error {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != value {
		return home.Refused{Msg: sentenceUnknownUser}
	}
	users, err := s.seerrUsers(ctx, conn)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(users, func(u seerrUser) bool { return u.ID == id })
	switch {
	case i < 0:
		return home.Refused{Msg: sentenceUnknownUser}
	case users[i].approvesOwn():
		return home.Refused{Msg: sentenceApprovesOwn}
	}
	return nil
}

// requestUser is the Seerr user an ask is filed as. A grown-up's is
// requestUserId. A kid's, and a bare wall's, is kidsRequestUserId, else
// requestUserId. ok is false when there is none.
func requestUser(conn *outside.Conn, grownUp bool) (id int64, ok bool) {
	keys := []string{fieldKidsRequestUser, fieldRequestUser}
	if grownUp {
		keys = keys[1:]
	}
	for _, k := range keys {
		n, err := strconv.ParseInt(strings.TrimSpace(conn.Setting(k)), 10, 64)
		if err == nil && n > 0 {
			return n, true
		}
	}
	return 0, false
}

func registerAsk(s *Service, api huma.API) {
	huma.Register(api, kit.Op("ask-for-movie-film", http.MethodPost, "/movies/films/{id}/ask", "Ask for a film", "Movies", auth.CapWall,
		kit.Tells(eventAsked, ID, "notices"),
		kit.Describe("Asks Seerr for the film, as the Seerr user a parent picked in Admin: the kids' user for a kid or a bare "+
			"wall (else the grown-ups' user), the grown-ups' user for a parent. The ask waits for approval in Seerr: the "+
			"answer is the film with state `waiting` and `seerrStatus` `pendingApproval`, and the Sync reads Seerr's yes or "+
			"no back within five minutes. Anyone at an enrolled screen may ask, a bare wall included; a service token may "+
			"not (403). Who asked is from the session (`askedBy`, absent for a bare wall), never the body. A film the reader "+
			"may not see is 404, as for any film. Asking again for a film already waiting, coming or at home changes "+
			"nothing and answers the film as it is, with no call to Seerr. Each person may ask for 5 films an hour and the "+
			"house for 15 (429). 409 with a sentence when asking is not set up or Seerr is not connected or would not take "+
			"it; 502 when it did not answer. Nothing is kept on our side when Seerr did not take the ask.")), s.ask)
}

type askOutput struct{ Body wire.FilmDetail }

func (s *Service) ask(ctx context.Context, in *filmInput) (*askOutput, error) {
	p := auth.From(ctx)
	if p.Kind == auth.KindService {
		return nil, kit.Fail(ctx, s.deps.Log, home.ErrForbidden)
	}
	f, err := s.visibleFilm(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	stated, err := s.stated(ctx, []Film{f})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	f = stated[0]
	switch f.State {
	case stateWaiting, stateComing, stateHome:
		return &askOutput{Body: toDetail(f)}, nil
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
	user, ok := requestUser(conn, p.Parent())
	if !ok {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceNotSetUp))
	}
	if sentence := s.asks.take(s.deps.Clock.Now(), askerKey(p)); sentence != "" {
		return nil, kit.Fail(ctx, s.deps.Log, kit.TryLater(sentence))
	}

	got, err := fileRequest(ctx, conn, root, user, f.ID)
	if err != nil {
		status := outside.StatusOf(err)
		if refusal, _, ok := outside.RefusalOf(err); ok && refusal == http.StatusForbidden {
			// Seerr does not know the request user, or will not let the key act as it.
			status = refusal
		}
		switch status {
		case http.StatusConflict:
			// Seerr has it already: nothing to file, nothing to keep.
			return &askOutput{Body: toDetail(f)}, nil
		case http.StatusForbidden, http.StatusBadRequest, http.StatusNotFound:
			kit.Log(ctx, s.deps.Log).Warn("movies: seerr would not take an ask", "film", f.ID, "status", status)
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse(sentenceRefused))
		}
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: ask seerr for film %d: %w", f.ID, refused(err)))
	}
	state, status, ok := stateOfRequest(got.seerrRequest)
	if !ok || state == stateDeclined {
		// Not a request we know how to say: keep nothing that claims it.
		return &askOutput{Body: toDetail(f)}, nil
	}
	by, _ := kit.Actor(ctx)
	if err := keepAsk(ctx, s.deps.DB, f.ID, by, got.ID, state, status, s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("movies: keep the ask for film %d: %w", f.ID, err))
	}
	thing := filmsThing
	if f.Age == AgeSevenUp {
		thing = sevenUpThing
	}
	kit.Logs(ctx, kit.LogLine{
		PersonID: by, Kind: "ask", Title: "Asked for " + f.Title, Thing: thing,
		Link: &kit.LogLink{Module: ID, Key: strconv.FormatInt(f.ID, 10)},
	})
	s.afterAsk(ctx, f, by, state)
	stated, err = s.stated(ctx, []Film{f})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &askOutput{Body: toDetail(stated[0])}, nil
}

// fileRequest is the filing step, apart from recording who asked: it asks
// Seerr for the film as the Seerr user, which a plain user's makes wait for
// approval there. It is the one place an ask leaves for Seerr.
func fileRequest(ctx context.Context, conn *outside.Conn, root string, user, film int64) (seerrFiled, error) {
	req := call(conn, root, "/request")
	req.Method = http.MethodPost
	req.Header.Set("X-API-User", strconv.FormatInt(user, 10))
	req.Body = map[string]any{"mediaType": "movie", "mediaId": film, "is4k": false}
	var got seerrFiled
	err := conn.JSON(ctx, req, &got)
	return got, err
}

// seerrFiled is Seerr's answer to a new request: the request and its id.
type seerrFiled struct {
	seerrRequest
}

// afterAsk records the ask and tells the parents, neither of which may fail
// the ask: Seerr has it by now.
func (s *Service) afterAsk(ctx context.Context, f Film, by int64, state string) {
	log := kit.Log(ctx, s.deps.Log)
	who := "Someone"
	if by != 0 {
		if person, err := s.deps.DB.PersonGet(ctx, by); err == nil {
			who = person.Name
		}
	}
	err := kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "ask", Subject: strconv.FormatInt(f.ID, 10), PersonID: by,
		Title: "Asked Seerr for " + f.Title, Detail: who + " asked for " + f.Title + ".",
	})
	if err != nil {
		log.Warn("movies: could not record an ask", "film", f.ID, "error", err)
	}
	if state != stateWaiting {
		// The request user is plain as far as the picker knew, so an ask that is
		// already approved means Seerr gave it rights since. The film keeps its
		// true state; the parents are told, once.
		err = kit.Record(ctx, s.deps, kit.Entry{
			Module: ID, Kind: "ask", Subject: strconv.FormatInt(f.ID, 10), PersonID: by,
			Title: "Seerr approved an ask on its own", Err: errSelfApproved, Refused: true,
			Detail: "The request user holds rights that approve its own requests.",
		})
		if err != nil {
			log.Warn("movies: could not record a self-approved ask", "film", f.ID, "error", err)
		}
		_, err = kit.Raise(ctx, s.deps, store.NoticeParams{
			Type: noticeSelfApproved, Subject: strconv.FormatInt(f.ID, 10), Title: sentenceSelfApproved,
		}, kit.ForParents())
		if err != nil {
			log.Warn("movies: could not raise the self-approved notice", "film", f.ID, "error", err)
		}
		return
	}
	_, err = kit.Raise(ctx, s.deps, store.NoticeParams{
		Type: noticeWaiting, Subject: strconv.FormatInt(f.ID, 10),
		Title:  who + " asked for " + f.Title,
		Detail: "It waits for your approval in Seerr.",
	}, kit.ForParents())
	if err != nil {
		log.Warn("movies: could not raise the waiting notice", "film", f.ID, "error", err)
	}
}

// askerKey is who the allowance counts: a person wherever they are signed
// in, else the screen nobody is signed in at.
func askerKey(p auth.Principal) string {
	if p.PersonID != 0 {
		return "person/" + strconv.FormatInt(p.PersonID, 10)
	}
	return "device/" + strconv.FormatInt(p.DeviceID, 10)
}
