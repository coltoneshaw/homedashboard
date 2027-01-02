package house_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/houselink"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const linkPath = "/api/v1/house/link"

// linkWorld is a server with House on and a live Home Assistant link
// token, whose secret it holds.
type linkWorld struct {
	env    *apitest.Env
	svc    *house.Service
	secret string
}

func newLinkWorld(t *testing.T, hello, heartbeat, pong time.Duration) *linkWorld {
	t.Helper()
	w := &linkWorld{}
	w.env = moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		w.svc = house.New(deps.For("house"))
		house.ShortenLink(w.svc, hello, heartbeat, pong)
		return []modules.Module{{
			ID: "house", Name: "House", About: "Lights, doors and the rest of the house.",
			Pages: []modules.Page{{Path: "/house"}}, Services: []any{w.svc},
		}}
	}))
	w.makeToken(t)
	return w
}

// makeToken makes the link token, revoking any old one.
func (w *linkWorld) makeToken(t *testing.T) {
	t.Helper()
	_, secret, _, err := w.env.Auth.HouseLinkTokenMake(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	w.secret = secret
}

// revoke revokes the link token as a parent does.
func (w *linkWorld) revoke(t *testing.T) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodDelete, "/api/v1/house/link/token", nil),
		http.StatusNoContent)
}

func quick(t *testing.T) *linkWorld {
	return newLinkWorld(t, 5*time.Second, time.Minute, 5*time.Second)
}

// dial opens the link with the token, or returns the refusal's status.
func (w *linkWorld) dial(t *testing.T, suffix string, header http.Header) (*websocket.Conn, int) {
	t.Helper()
	if header == nil {
		header = http.Header{"Authorization": {"Bearer " + w.secret}}
	}
	address := "ws" + strings.TrimPrefix(w.env.URL, "http") + linkPath + suffix
	c, resp, err := websocket.Dial(t.Context(), address, &websocket.DialOptions{
		HTTPHeader: header, HTTPClient: &http.Client{Transport: &http.Transport{}},
	})
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		if resp == nil {
			t.Fatalf("dial: %v", err)
		}
		return nil, resp.StatusCode
	}
	t.Cleanup(func() { _ = c.CloseNow() })
	return c, http.StatusSwitchingProtocols
}

func sendFrame(t *testing.T, c *websocket.Conn, frame string) {
	t.Helper()
	if err := c.Write(t.Context(), websocket.MessageText, []byte(frame)); err != nil {
		t.Fatalf("send: %v", err)
	}
}

func hello(versions string) string {
	return `{"type":"hello","protocols":` + versions + `,"integration":"0.1.0","homeAssistant":"2027.1.0"}`
}

// welcomed opens the link and says hello.
func (w *linkWorld) welcomed(t *testing.T) (*websocket.Conn, houselink.Welcome) {
	t.Helper()
	c, status := w.dial(t, "", nil)
	if status != http.StatusSwitchingProtocols {
		t.Fatalf("status %d, want the upgrade", status)
	}
	sendFrame(t, c, hello("[1]"))
	var got houselink.Welcome
	readJSON(t, c, &got)
	return c, got
}

func readJSON(t *testing.T, c *websocket.Conn, into any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, b, err := c.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
}

// refusedWith reads the error the wall sends and the close after it.
func refusedWith(t *testing.T, c *websocket.Conn, word string, code houselink.CloseCode) houselink.Error {
	t.Helper()
	var got houselink.Error
	readJSON(t, c, &got)
	if got.Type != "error" || got.Code != word || len(got.Message) == 0 || len(got.Message) > 200 {
		t.Fatalf("error %+v, want code %q and a message", got, word)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, _, err := c.Read(ctx)
	if status := websocket.CloseStatus(err); status != websocket.StatusCode(code) {
		t.Fatalf("closed with %d (%v), want %d", status, err, code)
	}
	return got
}

// Before the upgrade, the route takes only the link token, in a header,
// with no query, cookie or Origin.
func TestTheLinkIsRefusedBeforeTheUpgrade(t *testing.T) {
	t.Parallel()
	w := quick(t)
	_, ordinary, err := w.env.Auth.APITokenAdd(t.Context(), "Reader", auth.ScopeRead)
	if err != nil {
		t.Fatal(err)
	}
	bearer := "Bearer " + w.secret
	cases := []struct {
		name   string
		suffix string
		header http.Header
		want   int
	}{
		{"no bearer", "", http.Header{}, http.StatusUnauthorized},
		{"a wrong bearer", "", http.Header{"Authorization": {"Bearer wrong"}}, http.StatusUnauthorized},
		{"an ordinary token", "", http.Header{"Authorization": {"Bearer " + ordinary}}, http.StatusForbidden},
		{"an empty query", "?", http.Header{"Authorization": {bearer}}, http.StatusBadRequest},
		{"a query", "?access_token=x", http.Header{"Authorization": {bearer}}, http.StatusBadRequest},
		{"a cookie", "", http.Header{"Authorization": {bearer}, "Cookie": {"a=b"}}, http.StatusForbidden},
		{"an Origin", "", http.Header{"Authorization": {bearer}, "Origin": {"http://wall.test"}}, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := w.dial(t, tc.suffix, tc.header); got != tc.want {
				t.Fatalf("status %d, want %d", got, tc.want)
			}
		})
	}
}

// No link token: the route is not there, whatever else the request holds.
func TestWithNoLinkTokenTheRouteIsNotThere(t *testing.T) {
	t.Parallel()
	w := quick(t)
	old := w.secret
	w.revoke(t)
	cases := []struct {
		name   string
		suffix string
		header http.Header
	}{
		{"the old token", "", http.Header{"Authorization": {"Bearer " + old}}},
		{"no bearer", "", http.Header{}},
		{"a query and a cookie", "?token=x", http.Header{"Cookie": {"a=b"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := w.dial(t, tc.suffix, tc.header); got != http.StatusNotFound {
				t.Fatalf("status %d, want 404", got)
			}
		})
	}
}

// No token, 404; a token made, 401 without a bearer and the upgrade with
// it; the token revoked, the link closes with 4001 and the route is 404
// again.
func TestTheLinkIsThereOnlyWhileItIsTheWayIn(t *testing.T) {
	t.Parallel()
	w := quick(t)
	w.revoke(t)
	if _, got := w.dial(t, "", nil); got != http.StatusNotFound {
		t.Fatalf("no token: %d, want 404", got)
	}
	w.makeToken(t)
	if _, got := w.dial(t, "", http.Header{}); got != http.StatusUnauthorized {
		t.Fatalf("no bearer: %d, want 401", got)
	}
	c, welcome := w.welcomed(t)
	if welcome.Type != "welcome" || welcome.Protocol != houselink.Protocol || welcome.Wall == "" ||
		welcome.Limits != houselink.CurrentLimits() || welcome.HeartbeatSeconds != houselink.HeartbeatSeconds ||
		welcome.DeadlineSeconds != houselink.DeadlineSeconds {
		t.Fatalf("welcome %+v", welcome)
	}
	st := w.svc.LinkStatus(t.Context())
	if !st.Linked || st.Since.IsZero() || st.Caller == "" || st.Integration != "0.1.0" || st.HomeAssistant != "2027.1.0" {
		t.Fatalf("status %+v", st)
	}
	w.revoke(t)
	refusedWith(t, c, houselink.ErrorRevoked, houselink.CloseRevoked)
	if _, got := w.dial(t, "", nil); got != http.StatusNotFound {
		t.Fatalf("revoked: %d, want 404", got)
	}
}

// Making the token again closes the old one's link with 4001.
func TestANewTokenClosesTheOldLink(t *testing.T) {
	t.Parallel()
	w := quick(t)
	c, _ := w.welcomed(t)
	w.makeToken(t)
	// Making it through the route needs a PIN; the route tells this.
	w.env.Bus.Publish(t.Context(), events.Event{Type: "token.revoked", Topics: []string{"tokens"}})
	refusedWith(t, c, houselink.ErrorRevoked, houselink.CloseRevoked)
}

// Switching House off closes the link with 1000, and the route is 404.
func TestHouseOffClosesTheLink(t *testing.T) {
	t.Parallel()
	w := quick(t)
	c, _ := w.welcomed(t)
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPut, "/api/v1/modules/house",
		wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, _, err := c.Read(ctx)
	if status := websocket.CloseStatus(err); status != websocket.StatusNormalClosure {
		t.Fatalf("closed with %d (%v), want 1000", status, err)
	}
	if _, got := w.dial(t, "", nil); got != http.StatusNotFound {
		t.Fatalf("House off: %d, want 404", got)
	}
}

// Each refusal after the upgrade sends its error word, then closes with its
// code.
func TestTheLinkClosesWithItsCode(t *testing.T) {
	t.Parallel()
	big := `{"type":"hello","protocols":[1],"integration":"` + strings.Repeat("x", houselink.FrameBytes) + `"}`
	cases := []struct {
		name   string
		frames func(t *testing.T, c *websocket.Conn)
		word   string
		code   houselink.CloseCode
	}{
		{
			"no shared version", func(t *testing.T, c *websocket.Conn) { sendFrame(t, c, hello("[2,3]")) },
			houselink.ErrorVersion, houselink.CloseVersion,
		},
		{"a binary frame", func(t *testing.T, c *websocket.Conn) {
			if err := c.Write(t.Context(), websocket.MessageBinary, []byte(hello("[1]"))); err != nil {
				t.Fatal(err)
			}
		}, houselink.ErrorNotProtocol, houselink.CloseNotProtocol},
		{"not hello first", func(t *testing.T, c *websocket.Conn) {
			sendFrame(t, c, `{"type":"areas","areas":[]}`)
		}, houselink.ErrorNotProtocol, houselink.CloseNotProtocol},
		{
			"not JSON", func(t *testing.T, c *websocket.Conn) { sendFrame(t, c, "hello") },
			houselink.ErrorNotProtocol, houselink.CloseNotProtocol,
		},
		{
			"a frame over 64 KiB", func(t *testing.T, c *websocket.Conn) { sendFrame(t, c, big) },
			houselink.ErrorTooBig, houselink.CloseTooBig,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := quick(t)
			c, _ := w.dial(t, "", nil)
			tc.frames(t, c)
			got := refusedWith(t, c, tc.word, tc.code)
			if tc.code == houselink.CloseVersion && got.Message != "This wall speaks version 1 of the link. Update the integration." {
				t.Fatalf("message %q", got.Message)
			}
			if st := w.svc.LinkStatus(t.Context()); st.Refusal != tc.word {
				t.Fatalf("status %+v, want the refusal %q", st, tc.word)
			}
		})
	}
}

// After welcome the first frame may be a snapshot up to 1 MiB; then the
// limit is 64 KiB again, and a link refused as too big cannot come back for
// a minute.
func TestTheSnapshotHasItsOwnLimitAndTooBigCoolsOff(t *testing.T) {
	t.Parallel()
	w := quick(t)
	c, _ := w.welcomed(t)
	pad := strings.Repeat(" ", houselink.FrameBytes+10)
	sendFrame(t, c, `{"type":"snapshot","areas":[],"things":[]}`+pad)
	sendFrame(t, c, `{"type":"areas","areas":[]}`+pad)
	refusedWith(t, c, houselink.ErrorTooBig, houselink.CloseTooBig)
	waitDown(t, w)
	if _, got := w.dial(t, "", nil); got != http.StatusTooManyRequests {
		t.Fatalf("after 4004: %d, want 429", got)
	}
	w.env.Clock.Advance(61 * time.Second)
	if _, got := w.dial(t, "", nil); got != http.StatusSwitchingProtocols {
		t.Fatalf("a minute on: %d, want the upgrade", got)
	}
}

// The first link wins: a second is told another is linked and closed with
// 4003, and the first is not touched.
func TestASecondLinkIsRefused(t *testing.T) {
	t.Parallel()
	w := quick(t)
	first, _ := w.welcomed(t)
	second, _ := w.dial(t, "", nil)
	refusedWith(t, second, houselink.ErrorAlreadyLinked, houselink.CloseAlreadyLinked)
	sendFrame(t, first, `{"type":"snapshot","areas":[],"things":[]}`)
	if st := w.svc.LinkStatus(t.Context()); !st.Linked {
		t.Fatalf("the first link was dropped: %+v", st)
	}
}

// A link that says no hello in time is closed with 4006.
func TestHelloLateIsNotTheProtocol(t *testing.T) {
	t.Parallel()
	w := newLinkWorld(t, 100*time.Millisecond, time.Minute, 5*time.Second)
	c, _ := w.dial(t, "", nil)
	refusedWith(t, c, houselink.ErrorNotProtocol, houselink.CloseNotProtocol)
}

// A link that does not answer a ping is dropped, and the status says down.
func TestAMissedPongDropsTheLink(t *testing.T) {
	// Measures real time: the heartbeat is the link's own ticker. The pong
	// wait is long enough that a loaded runner still answers while it reads.
	t.Parallel()
	w := newLinkWorld(t, 5*time.Second, 100*time.Millisecond, 500*time.Millisecond)
	// The welcome proves the link is up; the client reads nothing after it,
	// so it sends no pong and the link drops.
	w.welcomed(t)
	waitDown(t, w)
	if st := w.svc.LinkStatus(t.Context()); st.Linked || st.Caller != "" || st.Since.IsZero() {
		t.Fatalf("status %+v, want down", st)
	}
}

// waitDown waits until the status says the link is down. It measures real
// time, the link runs on its own goroutines, and its bound holds on a
// loaded runner.
func waitDown(t *testing.T, w *linkWorld) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for w.svc.LinkStatus(t.Context()).Linked {
		if time.Now().After(deadline) {
			t.Fatal("the link stayed up")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
