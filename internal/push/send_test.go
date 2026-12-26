package push_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	deliveriesPath = "/api/v1/push/deliveries"
	appleHost      = "https://web.push.apple.com"
	// noticeWords are what a notice says on the wall: never in a push, an
	// answer to a phone or a log.
	noticeWords = "words-of-a-notice"
	theLine     = "Time to leave"
	neutral     = "Something new on the wall."
)

// post is one push as the push service got it.
type post struct {
	path   string
	header http.Header
	body   []byte
}

// service stands in for a push service. It takes every push, or answers with
// what a test sets.
type service struct {
	url    string
	mu     sync.Mutex
	status int
	posts  []post
}

func newService(t *testing.T) *service {
	t.Helper()
	s := &service{status: http.StatusCreated}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || r.Method != http.MethodPost {
			t.Errorf("the push service got %s: %v", r.Method, err)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.posts = append(s.posts, post{path: r.URL.Path, header: r.Header.Clone(), body: body})
		if s.status == http.StatusFound {
			w.Header().Set("Location", appleHost+"/elsewhere")
		}
		w.WriteHeader(s.status)
	}))
	t.Cleanup(srv.Close)
	s.url = srv.URL
	return s
}

func (s *service) answer(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *service) got() []post {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.posts)
}

// sending is a server that sends to phones, and the push service its pushes
// go to.
func sending(t *testing.T, opts ...apitest.Option) (*apitest.Env, *service) {
	t.Helper()
	s := newService(t)
	return ready(t, append([]apitest.Option{apitest.WithOutside(appleHost, s.url)}, opts...)...), s
}

// receiver is a phone's browser: what it subscribed with, and what it needs to
// read a push.
type receiver struct {
	*apitest.Client
	private *ecdh.PrivateKey
	secret  []byte
}

// turnedOn is a person's phone with notices on.
func turnedOn(t *testing.T, ts *apitest.Env, name string) *receiver {
	t.Helper()
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	r := &receiver{Client: phone(t, ts, name), private: private, secret: make([]byte, 16)}
	if _, err := rand.Read(r.secret); err != nil {
		t.Fatal(err)
	}
	send(t, typed(r.Client, name), http.MethodPut, subscriptionPath, wire.PushSubscribe{
		Endpoint: appleHost + r.path(),
		Keys: wire.PushKeys{
			P256dh: base64.RawURLEncoding.EncodeToString(private.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(r.secret),
		},
	}, http.StatusOK)
	return r
}

func (r *receiver) path() string { return fmt.Sprintf("/%s-%d", marker, r.DeviceID) }

// read opens a push as a browser does, by the RFC.
func (r *receiver) read(t *testing.T, body []byte) string {
	t.Helper()
	derive := func(secret, salt []byte, info string, size int) []byte {
		out, err := hkdf.Key(sha256.New, secret, salt, info, size)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	salt, from, sealed := body[:16], body[21:21+int(body[20])], body[21+int(body[20]):]
	sender, err := ecdh.P256().NewPublicKey(from)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := r.private.ECDH(sender)
	if err != nil {
		t.Fatal(err)
	}
	secret := derive(shared, r.secret, "WebPush: info\x00"+string(r.private.PublicKey().Bytes())+string(from), 32)
	block, err := aes.NewCipher(derive(secret, salt, "Content-Encoding: aes128gcm\x00", 16))
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	record, err := gcm.Open(nil, derive(secret, salt, "Content-Encoding: nonce\x00", 12), sealed, nil)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(string(bytes.TrimRight(record, "\x00")), "\x02")
}

// token is what a push carries.
func (r *receiver) token(t *testing.T, p post) string {
	t.Helper()
	var said struct {
		Version  int    `json:"v"`
		Delivery string `json:"d"`
	}
	if err := json.Unmarshal([]byte(r.read(t, p.body)), &said); err != nil || said.Version != 1 || said.Delivery == "" {
		t.Fatalf("the push holds %+v: %v", said, err)
	}
	return said.Delivery
}

// line asks for a push's line, and wants it.
func line(t *testing.T, c *apitest.Client, token string) string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, deliveriesPath, wire.PushFetch{Token: token})
	defer func() { _ = resp.Body.Close() }()
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control %q, want no-store", got)
	}
	return apitest.Decode[wire.PushLine](t, resp).Line
}

// leave raises a time-to-leave notice about a subject, changed by change.
func leave(t *testing.T, ts *apitest.Env, subject string, change ...func(*store.NoticeParams)) store.Notice {
	t.Helper()
	p := store.NoticeParams{Type: calendar.LeaveNotice, Subject: subject, Kind: "event", Level: "attention", Title: noticeWords, Count: 1}
	for _, c := range change {
		c(&p)
	}
	n, _, err := ts.DB.NoticeRaise(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func asUrgent(p *store.NoticeParams) { p.Level = "urgent" }

func run(t *testing.T, ts *apitest.Env) { t.Helper(); runJob(t, ts, "push.send") }

func change(t *testing.T, ts *apitest.Env, sql string, args ...any) {
	t.Helper()
	if err := store.Exec(t.Context(), ts.DB, "change rows", sql, args...); err != nil {
		t.Fatal(err)
	}
}

// states is each delivery's state and how often it was tried, oldest first.
func states(t *testing.T, ts *apitest.Env) string {
	t.Helper()
	got, err := store.QueryAll(t.Context(), ts.DB, "read rows", store.Value[string], `SELECT state || ' ' || attempts FROM push_deliveries ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(got, ", ")
}

// A notice goes to a phone as a random token, and the phone asks for its line.
func TestANoticeReachesAPhone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, urgency, ttl string
		change             func(*store.NoticeParams)
	}{
		{"attention", "normal", "3600", func(*store.NoticeParams) {}},
		{"urgent", "high", "3600", asUrgent},
		{"one that ends sooner", "normal", "600", func(p *store.NoticeParams) {
			at := apitest.Now.Add(10 * time.Minute)
			p.ExpiresAt = &at
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			fi := turnedOn(t, ts, "Fi")
			run(t, ts)
			if n := len(s.got()); n != 0 {
				t.Fatalf("%d pushes before any notice", n)
			}
			leave(t, ts, "a", tc.change)
			run(t, ts)
			run(t, ts)
			ts.Clock.Advance(time.Minute)
			run(t, ts)
			got := s.got()
			if len(got) != 1 {
				t.Fatalf("%d pushes, want one", len(got))
			}
			p := got[0]
			if p.path != fi.path() {
				t.Error("the push went to another address")
			}
			for name, want := range map[string]string{
				"Content-Encoding": `^aes128gcm$`, "Content-Type": `^application/octet-stream$`, "Ttl": "^" + tc.ttl + "$",
				"Urgency": "^" + tc.urgency + "$", "Topic": `^[A-Za-z0-9_-]{32}$`, "Authorization": `^vapid t=[^ ,]+, ?k=[^ ,]+$`,
			} {
				if !regexp.MustCompile(want).MatchString(p.header.Get(name)) {
					t.Errorf("%s does not match %s", name, want)
				}
			}
			for name := range p.header {
				if name == "Cookie" || name == "Referer" {
					t.Errorf("the push carries %s", name)
				}
			}
			if said := fi.read(t, p.body); strings.Contains(said, noticeWords) || strings.Contains(said, theLine) {
				t.Error("the push says what the notice is")
			}
			token := fi.token(t, p)
			for range 2 {
				if got := line(t, fi.Client, token); got != theLine {
					t.Errorf("the line is %q, want %q", got, theLine)
				}
			}
		})
	}
}

// A push goes to exactly the phones whose person GET /notices sends the
// notice to, and only for a type that has a line.
func TestWhoIsSentANotice(t *testing.T) {
	t.Parallel()
	named := func(t *testing.T, ts *apitest.Env, names ...string) []int64 {
		t.Helper()
		ids := make([]int64, 0, len(names))
		for _, name := range names {
			ids = append(ids, ts.Person(t, name).ID)
		}
		return ids
	}
	raise := func(change ...func(*store.NoticeParams)) func(*testing.T, *apitest.Env) {
		return func(t *testing.T, ts *apitest.Env) { t.Helper(); leave(t, ts, "a", change...) }
	}
	after := func(sql string) func(*testing.T, *apitest.Env) {
		return func(t *testing.T, ts *apitest.Env) { t.Helper(); change(t, ts, sql); leave(t, ts, "a") }
	}
	for _, tc := range []struct {
		name string
		do   func(*testing.T, *apitest.Env)
		want string
	}{
		{"everyone's", raise(), "Alex Fi Wren"},
		{"the parents'", raise(func(p *store.NoticeParams) { p.Audience = store.AudienceParents }), "Alex"},
		{"one that names Fi", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a", func(p *store.NoticeParams) { p.Audience, p.People = store.AudiencePeople, named(t, ts, "Fi") })
		}, "Alex Fi"},
		{"a page only the parents may open", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			if err := ts.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "calendar.page", Audience: store.AudienceParents}); err != nil {
				t.Fatal(err)
			}
			leave(t, ts, "a")
		}, "Alex"},
		{"a type with no line", raise(func(p *store.NoticeParams) { p.Type = "calendar.other" }), ""},
		{"a type switched off for phones", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			send(t, ts.AsParent(t), http.MethodPut, "/api/v1/modules/calendar/settings",
				json.RawMessage(`{"settings":{"phone":{"calendar.leave":false}}}`), http.StatusOK)
			leave(t, ts, "a")
		}, ""},
		{"a module that is off", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			send(t, ts.AsParent(t), http.MethodPut, "/api/v1/modules/calendar", wire.ModuleInput{IsEnabled: false}, http.StatusOK)
			leave(t, ts, "a")
		}, ""},
		{"one that ended", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a")
			change(t, ts, `UPDATE notices SET cleared_at = now()`)
		}, ""},
		{"one from ten minutes ago", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a")
			ts.Clock.Advance(10 * time.Minute)
		}, ""},
		{"one from nine minutes ago", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a")
			ts.Clock.Advance(9 * time.Minute)
		}, "Alex Fi Wren"},
		{"an inactive person's phone", after(`UPDATE people SET active = false WHERE name = 'Fi'`), "Alex Wren"},
		{"a revoked phone", after(`UPDATE devices SET revoked_at = now() WHERE id = (SELECT device_id FROM push_subscriptions s JOIN people p ON p.id = s.person_id WHERE p.name = 'Wren')`), "Alex Fi"},
		{"a phone from before the key changed", after(`UPDATE push_subscriptions SET vapid_id = '0123456789abcdef' WHERE person_id = (SELECT id FROM people WHERE name = 'Alex')`), "Fi Wren"},
		{"a parent who is now a kid", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			change(t, ts, `UPDATE people SET role = 'kid' WHERE name = 'Alex'`)
			leave(t, ts, "a", func(p *store.NoticeParams) { p.Audience = store.AudienceParents })
		}, ""},
		{"one that only counts further", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a")
			run(t, ts)
			ts.Clock.Advance(time.Minute)
			leave(t, ts, "a", func(p *store.NoticeParams) { p.Count = 2 })
		}, "Alex Fi Wren"},
		{"two notices", func(t *testing.T, ts *apitest.Env) {
			t.Helper()
			leave(t, ts, "a", func(p *store.NoticeParams) { p.Audience = store.AudienceParents })
			run(t, ts)
			leave(t, ts, "b", func(p *store.NoticeParams) { p.Audience = store.AudienceParents })
		}, "Alex Alex"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			whose := map[string]string{}
			for _, name := range []string{"Alex", "Fi", "Wren"} {
				whose[turnedOn(t, ts, name).path()] = name
			}
			tc.do(t, ts)
			run(t, ts)
			run(t, ts)
			posts := s.got()
			got := make([]string, 0, len(posts))
			for _, p := range posts {
				got = append(got, whose[p.path])
			}
			slices.Sort(got)
			if strings.Join(got, " ") != tc.want {
				t.Fatalf("sent to %q, want %q", strings.Join(got, " "), tc.want)
			}
		})
	}
}

// What a delivery was written for is asked again when it is sent.
func TestADeliveryIsCheckedAgainBeforeItGoes(t *testing.T) {
	t.Parallel()
	for name, sql := range map[string]string{
		"the notice ended":            `UPDATE notices SET cleared_at = now()`,
		"the notice is the parents'":  `UPDATE notices SET audience = 'parents'`,
		"the person is not active":    `UPDATE people SET active = false WHERE name = 'Fi'`,
		"the phone was removed":       `UPDATE devices SET revoked_at = now()`,
		"the key changed":             `UPDATE push_subscriptions SET vapid_id = '0123456789abcdef'`,
		"the delivery is an hour old": `UPDATE push_deliveries SET created_at = created_at - interval '1 hour'`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			turnedOn(t, ts, "Fi")
			leave(t, ts, "a")
			s.answer(http.StatusServiceUnavailable)
			run(t, ts)
			change(t, ts, sql)
			s.answer(http.StatusCreated)
			ts.Clock.Advance(time.Minute)
			run(t, ts)
			if n, got := len(s.got()), states(t, ts); n != 1 || got != "dropped 1" {
				t.Fatalf("%d tries and %q, want the first alone and dropped", n, got)
			}
		})
	}
}

func TestWhatAPushServiceAnswers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		status   int
		state    string
		kept     bool
		failures int
	}{
		{http.StatusCreated, "sent 1", true, 0},
		{http.StatusFound, "failed 1", true, 0},
		{http.StatusBadRequest, "failed 1", true, 1},
		{http.StatusUnauthorized, "failed 1", true, 1},
		{http.StatusForbidden, "failed 1", true, 1},
		{http.StatusNotFound, "", false, 0},
		{http.StatusGone, "", false, 0},
		{http.StatusRequestEntityTooLarge, "failed 1", true, 0},
		{http.StatusTooManyRequests, "waiting 1", true, 0},
		{http.StatusInternalServerError, "waiting 1", true, 0},
		{http.StatusServiceUnavailable, "waiting 1", true, 0},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			turnedOn(t, ts, "Fi")
			s.answer(tc.status)
			leave(t, ts, "a")
			run(t, ts)
			run(t, ts)
			if n := len(s.got()); n != 1 {
				t.Errorf("%d tries, want one", n)
			}
			if got := states(t, ts); got != tc.state {
				t.Errorf("the delivery is %q, want %q", got, tc.state)
			}
			got, err := store.QueryAll(t.Context(), ts.DB, "read rows", store.Value[int], `SELECT failures FROM push_subscriptions`)
			if err != nil {
				t.Fatal(err)
			}
			if (len(got) == 1) != tc.kept || tc.kept && got[0] != tc.failures {
				t.Errorf("failures of the phones kept: %v, want kept %t with %d", got, tc.kept, tc.failures)
			}
		})
	}
}

// A push that did not arrive goes again after 30 seconds, 2 minutes and 10
// minutes, each time with a new token, and then no more.
func TestAPushGoesAgain(t *testing.T) {
	t.Parallel()
	ts, s := sending(t)
	fi := turnedOn(t, ts, "Fi")
	leave(t, ts, "a")
	s.answer(http.StatusServiceUnavailable)
	run(t, ts)
	for i, wait := range []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute} {
		ts.Clock.Advance(wait - time.Second)
		run(t, ts)
		if n := len(s.got()); n != i+1 {
			t.Fatalf("%d tries a second before wait %d is over, want %d", n, i+1, i+1)
		}
		ts.Clock.Advance(time.Second)
		run(t, ts)
		if n := len(s.got()); n != i+2 {
			t.Fatalf("%d tries after wait %d, want %d", n, i+1, i+2)
		}
	}
	if got := states(t, ts); got != "failed 4" {
		t.Fatalf("the delivery is %q, want it failed after four", got)
	}
	ts.Clock.Advance(30 * time.Minute)
	run(t, ts)
	got := s.got()
	if len(got) != 4 {
		t.Fatalf("%d tries, want four", len(got))
	}
	first, last := fi.token(t, got[0]), fi.token(t, got[3])
	if first == last || got[0].header.Get("Topic") != got[3].header.Get("Topic") {
		t.Error("a try again has a new token and the same topic")
	}
	send(t, fi.Client, http.MethodPost, deliveriesPath, wire.PushFetch{Token: first}, http.StatusNotFound)
	if got := line(t, fi.Client, last); got != theLine {
		t.Errorf("the last token's line is %q", got)
	}
}

// A phone its service refuses five times in a row over a day is removed. One
// push that arrives starts the count again.
func TestAPhoneThatIsRefusedIsRemoved(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		apart    time.Duration
		tries    int
		arrives  int
		wantKept bool
	}{
		{"four in a day", 8 * time.Hour, 4, 0, true},
		{"five in an hour", 10 * time.Minute, 5, 0, true},
		{"five over a day", 7 * time.Hour, 5, 0, false},
		{"the third arrives", 7 * time.Hour, 5, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			turnedOn(t, ts, "Fi")
			for i := range tc.tries {
				s.answer(http.StatusForbidden)
				if i+1 == tc.arrives {
					s.answer(http.StatusCreated)
				}
				leave(t, ts, fmt.Sprint(i), asUrgent)
				run(t, ts)
				ts.Clock.Advance(tc.apart)
			}
			if n := len(s.got()); n != tc.tries {
				t.Errorf("%d pushes, want %d", n, tc.tries)
			}
			if kept := rows(t, ts) == 1; kept != tc.wantKept {
				t.Fatalf("kept: %t, want %t", kept, tc.wantKept)
			}
		})
	}
}

// Quiet hours drop what is not urgent, and nothing dropped comes later.
func TestQuietHours(t *testing.T) {
	t.Parallel()
	at := func(hour, minute int) *dates.TimeOfDay { return &dates.TimeOfDay{Hour: hour, Minute: minute} }
	for _, tc := range []struct {
		name     string
		from, to *dates.TimeOfDay
		change   func(*store.NoticeParams)
		want     int
	}{
		// The test's clock says 10:05 in the household's zone.
		{"now", at(10, 0), at(11, 0), func(*store.NoticeParams) {}, 0},
		{"now, urgent", at(10, 0), at(11, 0), asUrgent, 1},
		{"through the night till now", at(22, 0), at(10, 5), func(*store.NoticeParams) {}, 1},
		{"off", nil, nil, func(*store.NoticeParams) {}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			turnedOn(t, ts, "Fi")
			in := wire.PhoneQuietHours{Start: "22:00", End: "06:00"}
			if tc.from != nil {
				in = wire.PhoneQuietHours{Enabled: true, Start: tc.from.String(), End: tc.to.String()}
			}
			send(t, ts.AsParent(t), http.MethodPut, "/api/v1/settings", wire.SettingsInput{PhoneQuietHours: &in}, http.StatusOK)
			leave(t, ts, "a", tc.change)
			run(t, ts)
			ts.Clock.Advance(time.Hour)
			run(t, ts)
			if n := len(s.got()); n != tc.want {
				t.Fatalf("%d pushes, want %d", n, tc.want)
			}
		})
	}
}

// A phone gets six pushes in an hour and thirty in a day; the rest are
// dropped, urgent or not.
func TestAPhoneGetsOnlySoMany(t *testing.T) {
	t.Parallel()
	ts, s := sending(t)
	turnedOn(t, ts, "Fi")
	burst := func(hour, want int) {
		t.Helper()
		for i := range 7 {
			leave(t, ts, fmt.Sprintf("%d-%d", hour, i), asUrgent)
		}
		run(t, ts)
		if n := len(s.got()); n != want {
			t.Fatalf("hour %d: %d pushes in all, want %d", hour, n, want)
		}
		ts.Clock.Advance(61 * time.Minute)
	}
	for hour := range 5 {
		burst(hour, 6*(hour+1))
	}
	burst(5, 30)
	ts.Clock.Advance(24 * time.Hour)
	burst(6, 36)
}

// One run sends twenty, and the next goes on where it stopped.
func TestARunSendsOnlySoMany(t *testing.T) {
	t.Parallel()
	ts, s := sending(t)
	for range 4 {
		turnedOn(t, ts, "Fi")
	}
	for i := range 6 {
		leave(t, ts, fmt.Sprint(i))
	}
	run(t, ts)
	if n := len(s.got()); n != 20 {
		t.Fatalf("%d pushes in one run, want 20", n)
	}
	run(t, ts)
	if n := len(s.got()); n != 24 {
		t.Fatalf("%d pushes after two runs, want 24", n)
	}
}

// Two servers over one database send each push once.
func TestTwoServersSendAPushOnce(t *testing.T) {
	t.Parallel()
	ts, s := sending(t)
	for _, name := range []string{"Alex", "Fi", "Wren"} {
		turnedOn(t, ts, name)
	}
	for i := range 3 {
		leave(t, ts, fmt.Sprint(i))
	}
	other := ts.Twin(t)
	var wg sync.WaitGroup
	for _, env := range []*apitest.Env{ts, other, ts, other} {
		job := jobOf(t, env, "push.send")
		wg.Go(func() {
			if err := job.Run(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := len(s.got()); n != 9 {
		t.Fatalf("%d pushes, want nine", n)
	}
}

// The reading of notices stays behind what is newer than 30 seconds, so a
// notice whose transaction ends late is still read.
func TestANoticeWrittenLateIsStillSent(t *testing.T) {
	t.Parallel()
	ts, s := sending(t)
	turnedOn(t, ts, "Fi")
	late := leave(t, ts, "late")
	change(t, ts, `UPDATE notices SET cleared_at = $1`, apitest.Now)
	leave(t, ts, "early")
	run(t, ts)
	// Until now no reader could see it, as with a transaction not yet ended.
	change(t, ts, `UPDATE notices SET cleared_at = NULL WHERE id = $1`, late.ID)
	ts.Clock.Advance(10 * time.Second)
	run(t, ts)
	if n := len(s.got()); n != 2 {
		t.Fatalf("%d pushes, want both notices'", n)
	}
}

// Only the phone a push went to is told its line, and it is worked out for
// the phone's person as they are now.
func TestWhoIsToldALine(t *testing.T) {
	t.Parallel()
	same := func(_ *testing.T, _ *apitest.Env, fi *apitest.Client) *apitest.Client { return fi }
	after := func(sql string) func(*testing.T, *apitest.Env, *apitest.Client) *apitest.Client {
		return func(t *testing.T, ts *apitest.Env, fi *apitest.Client) *apitest.Client {
			t.Helper()
			change(t, ts, sql)
			return fi
		}
	}
	signedOut := func(c *apitest.Client) *apitest.Client {
		c = c.With("X-Test", "signed out")
		c.SetCookie(auth.PinCookieName, "")
		return c
	}
	for _, tc := range []struct {
		name   string
		client func(*testing.T, *apitest.Env, *apitest.Client) *apitest.Client
		status int
		line   string
	}{
		{"the phone", same, http.StatusOK, theLine},
		{"the phone, signed out", func(_ *testing.T, _ *apitest.Env, fi *apitest.Client) *apitest.Client { return signedOut(fi) }, http.StatusOK, theLine},
		{"the phone, 59 minutes on", func(_ *testing.T, ts *apitest.Env, fi *apitest.Client) *apitest.Client {
			ts.Clock.Advance(59 * time.Minute)
			return signedOut(fi)
		}, http.StatusOK, theLine},
		{"the phone, an hour on", func(_ *testing.T, ts *apitest.Env, fi *apitest.Client) *apitest.Client {
			ts.Clock.Advance(time.Hour)
			return signedOut(fi)
		}, http.StatusNotFound, ""},
		{"her other phone", func(t *testing.T, ts *apitest.Env, _ *apitest.Client) *apitest.Client { return phone(t, ts, "Fi") }, http.StatusNotFound, ""},
		{"a parent's phone", func(t *testing.T, ts *apitest.Env, _ *apitest.Client) *apitest.Client { return phone(t, ts, "Alex") }, http.StatusNotFound, ""},
		{"the wall", func(t *testing.T, ts *apitest.Env, _ *apitest.Client) *apitest.Client { return ts.AsDevice(t) }, http.StatusNotFound, ""},
		{"a service token", func(t *testing.T, ts *apitest.Env, _ *apitest.Client) *apitest.Client {
			return ts.AsService(t, auth.ScopeAdmin)
		}, http.StatusNotFound, ""},
		{"nobody at all", func(_ *testing.T, ts *apitest.Env, _ *apitest.Client) *apitest.Client { return ts.Anonymous() }, http.StatusUnauthorized, ""},
		{"a notice that ended", after(`UPDATE notices SET cleared_at = now()`), http.StatusOK, neutral},
		{"a notice that is now the parents'", after(`UPDATE notices SET audience = 'parents'`), http.StatusOK, neutral},
		{"a person who is not active", func(t *testing.T, ts *apitest.Env, fi *apitest.Client) *apitest.Client {
			t.Helper()
			change(t, ts, `UPDATE people SET active = false WHERE name = 'Fi'`)
			return signedOut(fi)
		}, http.StatusOK, neutral},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts, s := sending(t)
			fi := turnedOn(t, ts, "Fi")
			leave(t, ts, "a")
			run(t, ts)
			token := fi.token(t, s.got()[0])
			c := tc.client(t, ts, fi.Client)
			if tc.status != http.StatusOK {
				send(t, c, http.MethodPost, deliveriesPath, wire.PushFetch{Token: token}, tc.status)
				return
			}
			if got := line(t, c, token); got != tc.line {
				t.Fatalf("the line is %q, want %q", got, tc.line)
			}
		})
	}
}

func TestATokenNobodySentIsNotFound(t *testing.T) {
	t.Parallel()
	ts, _ := sending(t)
	fi := turnedOn(t, ts, "Fi")
	send(t, fi.Client, http.MethodPost, deliveriesPath, wire.PushFetch{Token: strings.Repeat("A", 22)}, http.StatusNotFound)
}

// Sending leaves no address, key, token or notice's words in the server's
// log, in Admin or in a table, whatever the push service answers.
func TestSendingShowsNoSecret(t *testing.T) {
	t.Parallel()
	log := &apitest.LogBuffer{}
	key, s := vapidKey(t), newService(t)
	ts := moduletest.New(t, withKey(key), withHTTPS(), apitest.WithOutside(appleHost, s.url),
		apitest.WithLog(slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	fi := turnedOn(t, ts, "Fi")
	answers := []int{http.StatusCreated, http.StatusFound, http.StatusForbidden, http.StatusServiceUnavailable, http.StatusCreated, http.StatusGone}
	tokens := make([]string, 0, len(answers))
	for i, status := range answers {
		s.answer(status)
		leave(t, ts, fmt.Sprint(i))
		run(t, ts)
		got := s.got()
		tokens = append(tokens, fi.token(t, got[len(got)-1]))
		if status == http.StatusCreated {
			line(t, fi.Client, tokens[i])
		}
	}
	parent := ts.AsParent(t)
	var said strings.Builder
	for _, path := range []string{"/api/v1/logs", "/api/v1/integrations", subscriptionsPath, fmt.Sprintf("/api/v1/log?personId=%d", fi.PersonID)} {
		said.WriteString(send(t, parent, http.MethodGet, path, nil, http.StatusOK))
	}
	stored, err := store.QueryAll(t.Context(), ts.DB, "read rows", store.Value[string],
		`SELECT row_to_json(s)::text FROM push_subscriptions s UNION ALL SELECT row_to_json(d)::text FROM push_deliveries d`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(said.String(), "Sent 1, removed 0") || !strings.Contains(said.String(), "Sent 0, removed 1") {
		t.Fatal("Admin's log does not hold the lines this test looks through")
	}
	secrets := append([]string{marker, base64.RawURLEncoding.EncodeToString(fi.secret), key, noticeWords}, tokens...)
	for name, text := range map[string]string{"Admin": said.String(), "the server's log": log.String(), "the tables": strings.Join(stored, "\n")} {
		for i, secret := range secrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s holds secret %d", name, i)
			}
		}
	}
}

// Admin draws the switches from this list.
func TestTheTypesPhonesAreTold(t *testing.T) {
	t.Parallel()
	ts := ready(t)
	parent := ts.AsParent(t)
	film := wire.PushType{Type: "movies.ready", Module: "movies", Line: "A film is ready", Phone: true}
	// wantLeave holds the calendar's switch, and the movies' never moves with it.
	wantLeave := func(on bool) {
		t.Helper()
		leave := wire.PushType{Type: calendar.LeaveNotice, Module: "calendar", Line: theLine, Phone: on}
		if got := phones(t, ts).Types; len(got) != 2 || !slices.Contains(got, leave) || !slices.Contains(got, film) {
			t.Fatalf("types %+v, want %+v and %+v", got, leave, film)
		}
	}
	wantLeave(true)
	put := func(body string) {
		t.Helper()
		send(t, parent, http.MethodPut, "/api/v1/modules/calendar/settings", json.RawMessage(body), http.StatusOK)
	}
	put(`{"settings":{"phone":{"calendar.leave":false}}}`)
	// Another form of the same module, which knows nothing of phones.
	put(`{"settings":{"leaveMinutes":20}}`)
	wantLeave(false)
	put(`{"settings":{"phone":{}}}`)
	wantLeave(true)
}
