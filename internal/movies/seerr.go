package movies

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seerr is the family's own request manager. Its API key is Seerr's one
// administrator key, so it is the strongest secret the server holds: it is
// read from INTEGRATION_SEERR_API_KEY and nowhere else, sent only in the
// X-Api-Key header to the address a parent typed, and never logged.
//
// What is asked of it, from Seerr's own OpenAPI file (seerr-api.yml), all
// under {address}/api/v1:
//
//	GET /auth/me                 the user the key acts as; 401 without a good key
//	GET /status                  public; proves nothing about the key
//	GET /search                  movies, shows and people mixed
//	GET /discover/movies         with date filters; /discover/movies/upcoming
//	GET /movie/{id}              with releases, TMDB's release_dates
//	GET /request, POST /request  who asked for what, and asking
//	GET /media, GET /user
//
// and, outside /api/v1, the image proxy /imageproxy/tmdb/t/p/w500/<file>.jpg.
const (
	// SeerrKey names the integration in the environment, the database and
	// the log: INTEGRATION_SEERR_API_KEY is its key.
	SeerrKey = "seerr"
	// StandInAddress is the address the Seerr field defaults to when the
	// server was started with MOCK_SEERR_URL: the app reroutes it there.
	StandInAddress = "http://seerr.stand-in"
	// StandInAPIKey is the made-up key the stand-in Seerr
	// (internal/mock/seerr) accepts, used in place of the real one.
	StandInAPIKey = "mock-seerr-key" //nolint:gosec // G101: made up, and the only one the stand-in takes
)

// StandIn is how the platform reroutes Seerr to its stand-in. Seerr has no
// fixed address: a parent types their own. The stand-in is the address the
// field defaults to, and the key is made up, so the real one is never sent to
// it.
var StandIn = home.StandIn{
	Key: SeerrKey, Name: "Seerr", Made: "films", Variable: "MOCK_SEERR_URL",
	Secrets: map[string]string{"API_KEY": StandInAPIKey},
	Routes:  []home.StandInRoute{{From: StandInAddress}},
}

// Integrations is the outside system the module reads.
func (s *Service) Integrations() []home.Integration {
	field := home.Field{
		Key: "address", Label: "Seerr address", Required: true, Address: true,
		Help: "Where your Seerr answers, such as http://seerr.local:5055. Only you can set it: the server will call it.",
	}
	if s.deps.Outside.Rerouted(StandInAddress) {
		field.Default = StandInAddress
	}
	return []home.Integration{{
		Key:    SeerrKey,
		Name:   "Seerr",
		Detail: "New releases, search, requests and what is already at home.",
		Secrets: []home.Secret{{
			Name: "API_KEY", Label: "API key", Help: "Seerr's API key, from Settings, General.",
		}},
		Hint:    s.hint,
		StandIn: &StandIn,
		Fields: []home.Field{field, {
			Key: fieldRequestUser, Label: "Seerr user for grown-ups' asks",
			Help:    "Grown-ups' asks are filed as this Seerr user. Pick a plain user, so each ask waits for approval in Seerr.",
			Choices: s.userChoices, Valid: s.validUser, Named: s.userNamed,
		}, {
			Key: fieldKidsRequestUser, Label: "Seerr user for kids' asks",
			Help:    "Kids' asks are filed as this Seerr user, or as the grown-ups' user when this is left empty.",
			Choices: s.userChoices, Valid: s.validUser, Named: s.userNamed,
		}},
		Check: check,
		Sync:  &home.Sync{Every: mirrorEvery, Run: s.pull},
	}}
}

// base is the address a parent gave, made safe to call: an http or https
// address with a host and nothing that could change where a call goes (no
// sign-in in it, no query, no fragment). The error is for the log.
func base(conn *outside.Conn) (string, error) {
	raw := strings.TrimRight(strings.TrimSpace(conn.Setting("address")), "/")
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("movies: the seerr address is not an http or https address: %w", outside.ErrNotConfigured)
	}
	return raw, nil
}

// call is a GET to Seerr's API with the key. Redirects stay on the host the
// parent typed, since the key is sent in a header that a redirect carries.
func call(conn *outside.Conn, root, path string) outside.Call {
	return outside.Call{
		URL:      root + "/api/v1" + path,
		Header:   http.Header{"X-Api-Key": {conn.Secret("API_KEY").Reveal()}},
		Redact:   []outside.Secret{conn.Secret("API_KEY")},
		SameHost: true,
	}
}

// refused says a key Seerr turned away, in the words Admin has for a
// connection that has to be made again.
func refused(err error) error {
	if errors.Is(err, outside.ErrRefused) {
		return fmt.Errorf("%w: %w", err, outside.ErrRevoked)
	}
	return err
}

// why says in a few words why a call failed, for a log line. The error
// itself names the address it called, so it never goes in a log.
func why(err error) string {
	var fault posterError
	switch status := outside.StatusOf(err); {
	case err == nil:
		return ""
	case errors.As(err, &fault):
		return fault.words
	case status != 0:
		return "seerr answered " + strconv.Itoa(status)
	case errors.Is(err, outside.ErrRefused):
		return "seerr refused the key"
	case errors.Is(err, errNotAFilm):
		return "seerr's answer was not a film"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "the call ran out of time"
	}
	return "no usable answer"
}

// check proves the address and the key. /status is public, so it would pass
// with a wrong key; /auth/me needs the key, and what it answers must be a
// user, which a web page that is not Seerr will not be.
func check(ctx context.Context, conn *outside.Conn) error {
	root, err := base(conn)
	if err != nil {
		return err
	}
	var me struct {
		ID int64 `json:"id"`
	}
	if err := conn.JSON(ctx, call(conn, root, "/auth/me"), &me); err != nil {
		return fmt.Errorf("movies: ask seerr who the key is: %w", refused(err))
	}
	if me.ID <= 0 {
		return fmt.Errorf("movies: seerr did not name a user: %w", outside.ErrUnreachable)
	}
	return nil
}

// hint says what is left to set once Seerr is connected: who asks are filed
// as. When that is set and a sync has gone through with no film in what it
// kept, it says the key shows none. While it is not connected the
// connection's own state speaks. It reads only what is kept.
func (s *Service) hint(ctx context.Context, settings map[string]string, state string) string {
	if state != kit.IntegrationConnected {
		return ""
	}
	if strings.TrimSpace(settings[fieldRequestUser]) == "" {
		return "Asking is not set up. Pick who files asks."
	}
	if s.neverReadAFilm(ctx) {
		return noFilmsHint
	}
	return ""
}

// noFilmsHint is what Admin says beside a Seerr that gave no film.
const noFilmsHint = "Connected. Seerr shows this key no films."

// neverReadAFilm is whether a real sync has read Seerr through (its shelf
// has a time and no seeded film is left) and kept no film at all. A check
// alone writes none of that, so it never counts.
func (s *Service) neverReadAFilm(ctx context.Context) bool {
	db := s.deps.DB
	at, err := shelfTime(ctx, db, shelfNew)
	if err != nil || at == nil {
		return false
	}
	seeded, err := seededOn(ctx, db, shelfNew)
	if err != nil || seeded {
		return false
	}
	seeded, err = seededOn(ctx, db, stateHome)
	if err != nil || seeded {
		return false
	}
	has, err := store.QueryOne(ctx, db, "check for any read film", store.Value[bool], `
SELECT EXISTS (SELECT 1 FROM movie_shelf_films) OR EXISTS (SELECT 1 FROM movie_seerr_films)`)
	return err == nil && !has
}
