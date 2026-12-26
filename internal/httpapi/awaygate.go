package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// awayRoute is one operation a wall may still call while the household is
// away.
type awayRoute struct {
	// method and path are the operation's own; "{id}" stands for one segment.
	method, path string
	// keepsWho lets the request keep who is asking. Every other route answers
	// the bare screen, whoever is signed in on it.
	keepsWho bool
}

// awayRoutes is everything under APIPrefix an away wall may call. A route
// that is not here is hidden from it, so a new route starts hidden. Adding
// one shows it to whoever stands at the wall of an empty house: it needs a
// security review.
var awayRoutes = []awayRoute{
	{method: http.MethodGet, path: "/session"},
	{method: http.MethodGet, path: "/away"},
	{method: http.MethodPut, path: "/away", keepsWho: true},
	{method: http.MethodGet, path: "/notices"},
	{method: http.MethodDelete, path: "/notices/{id}", keepsWho: true},
	{method: http.MethodGet, path: "/health"},
	{method: http.MethodGet, path: "/events"},
}

// matches reports whether a request is for this route.
func (a awayRoute) matches(method, urlPath string) bool {
	rest, ok := strings.CutPrefix(urlPath, APIPrefix)
	if !ok || method != a.method {
		return false
	}
	want, got := strings.Split(a.path, "/"), strings.Split(rest, "/")
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		if want[i] == "{id}" {
			if got[i] == "" {
				return false
			}
			continue
		}
		if want[i] != got[i] {
			return false
		}
	}
	return true
}

func awayAllows(method, urlPath string) bool {
	for _, a := range awayRoutes {
		if a.matches(method, urlPath) {
			return true
		}
	}
	return false
}

// awayKeepsWho reports whether an operation keeps who is asking at an away
// wall.
func awayKeepsWho(op *huma.Operation) bool {
	for _, a := range awayRoutes {
		if a.method == op.Method && a.path == op.Path {
			return a.keepsWho
		}
	}
	return false
}

// underAPI reports whether a path is the API's. What is not is the page and
// its files, which hold nothing of the household's (a test holds that).
func underAPI(urlPath string) bool {
	return urlPath == APIPrefix || strings.HasPrefix(urlPath, APIPrefix+"/")
}

// awayGate hides the household from its walls while it is away: a wall gets
// awayRoutes and nothing else, and every other request under the API is
// answered as a path that does not exist, before anything about it is looked
// at. It keys on the device cookie and not on who the request resolves to, so
// a wall behind the household sign-in is still a wall. Only a device of the
// kind "wall" is hidden from: a phone, a browser and a token are not.
func (s *Server) awayGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !underAPI(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		away, err := s.isAwayWall(r)
		switch {
		case err != nil:
			// Not knowing is not a reason to show anything.
			kit.Log(r.Context(), s.log).Error("could not tell whether this is an away wall", "error", err)
			writeProblem(w, http.StatusInternalServerError, "Internal Server Error", "internal error")
		case !away:
			next.ServeHTTP(w, r)
		case !awayAllows(r.Method, r.URL.Path):
			nothingHere(w, r)
		default:
			next.ServeHTTP(w, r.WithContext(kit.WithAwayWall(r.Context())))
		}
	})
}

// isAwayWall reports whether a request comes from an enrolled wall while the
// household is away. The device is looked up as Resolve looks it up, so a
// revoked or unknown cookie is not a wall. It finishes when the client has
// left, so what follows logs that request as it always did.
func (s *Server) isAwayWall(r *http.Request) (bool, error) {
	cookie, err := r.Cookie(auth.DeviceCookieName)
	if err != nil || cookie.Value == "" {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), awayCheckLimit)
	defer cancel()
	device, err := s.db.DeviceByTokenHash(ctx, auth.HashToken(cookie.Value))
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("httpapi: away gate device: %w", err)
	}
	if device.Kind != wallKind {
		return false, nil
	}
	away, err := s.db.AwayGet(ctx)
	if err != nil {
		return false, fmt.Errorf("httpapi: away gate: %w", err)
	}
	return away.On(), nil
}

// awayCheckLimit is how long the gate may ask the database who a request is
// from; past it the request fails.
const awayCheckLimit = 10 * time.Second

// wallKind is the kind of a device that hangs in the house.
const wallKind = "wall"

// nothingHereDetail is the sentence of the one 404 for a path under the API
// that nothing answers.
const nothingHereDetail = "Nothing here."

// nothingHere answers a path under the API that does not exist, and is what
// an away wall gets for everything hidden from it. It is one function so the
// two are the same to the byte.
func nothingHere(w http.ResponseWriter, _ *http.Request) {
	writeProblem(w, http.StatusNotFound, "Not Found", nothingHereDetail)
}

// errNothingHere is nothingHere from inside a handler: huma writes it as the
// same bytes and headers.
func errNothingHere() error { return huma.Error404NotFound(nothingHereDetail) }

// writeProblem answers outside huma as huma answers an error.
func writeProblem(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "{\"title\":%q,\"status\":%d,\"detail\":%q}\n", title, status, detail)
}

// awaySession is all of wire.Session an away wall is sent: what the clock
// needs. A field added to wire.Session is not sent until it is added here.
type awaySession struct {
	Authenticated  bool      `json:"authenticated"`
	Kind           string    `json:"kind"`
	DeviceID       *int64    `json:"deviceId"`
	DeviceKind     *string   `json:"deviceKind"`
	IsLocked       bool      `json:"isLocked"`
	CanAdmin       bool      `json:"canAdmin"`
	Away           bool      `json:"away"`
	ServerTime     time.Time `json:"serverTime"`
	Timezone       string    `json:"timezone"`
	IdleSeconds    int       `json:"idleSeconds"`
	PinIdleSeconds int       `json:"pinIdleSeconds"`
	LayoutMode     string    `json:"layoutMode"`
	ColorScheme    string    `json:"colorScheme"`
	Version        string    `json:"version"`
}

// awayNotice is all of wire.Notice an away wall is sent. What the room needs
// to read is in the title: the detail and what raised it are not sent.
type awayNotice struct {
	ID        int64     `json:"id"`
	Level     string    `json:"level"`
	Title     string    `json:"title"`
	Kind      string    `json:"kind"`
	CreatedAt time.Time `json:"createdAt"`
}

type awayNoticeList struct {
	Notices []awayNotice `json:"notices"`
}

// cutForAway is the last step before a body is written: at an away wall the
// session and the notices lose every field that is not on its list.
func cutForAway(ctx huma.Context, _ string, body any) (any, error) {
	if !kit.AwayWall(ctx.Context()) {
		return body, nil
	}
	switch b := body.(type) {
	case wire.Session:
		return awaySession{
			Authenticated: b.Authenticated, Kind: b.Kind, DeviceID: b.DeviceID, DeviceKind: b.DeviceKind,
			IsLocked: b.IsLocked, Away: true, ServerTime: b.ServerTime, Timezone: b.Timezone,
			IdleSeconds: b.IdleSeconds, PinIdleSeconds: b.PinIdleSeconds,
			LayoutMode: b.LayoutMode, ColorScheme: b.ColorScheme, Version: b.Version,
		}, nil
	case wire.NoticeList:
		out := awayNoticeList{Notices: make([]awayNotice, 0, len(b.Notices))}
		for i := range b.Notices {
			n := &b.Notices[i]
			out.Notices = append(out.Notices, awayNotice{ID: n.ID, Level: n.Level, Title: n.Title, Kind: n.Kind, CreatedAt: n.CreatedAt})
		}
		return out, nil
	}
	return body, nil
}

// noticeReader is which notices this request reads and takes down: its
// viewer's, and at an away wall only the urgent ones for everyone that the
// bare wall reads, whoever is signed in there.
func (s *Server) noticeReader(ctx context.Context) (store.NoticeReader, error) {
	viewer := auth.From(ctx)
	if kit.AwayWall(ctx) {
		viewer = auth.Principal{Kind: auth.KindDevice}
	}
	r, err := home.NoticeReaderFor(ctx, s.home, viewer)
	r.OnlyUrgentForEveryone = kit.AwayWall(ctx)
	return r, err
}
