package rewards_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestUndoingAChoice(t *testing.T) {
	t.Parallel()
	const (
		mine   = "Only the person who chose this can give it back."
		later  = "Only a parent can give this back now."
		spin   = "A spin cannot be taken back. Ask a parent."
		five   = 5 * time.Minute
		inTime = time.Minute
	)
	// chose: "fi" signed in; "wall" a bare wall naming nobody; "wallFi" a bare
	// wall naming Fi. by: "wall" is the screen that bought, "wall2" another.
	tests := []struct {
		name     string
		kind     string
		chose    string
		by       string
		wait     time.Duration
		status   int
		sentence string
	}{
		{"the chooser within 5 minutes", "buy", "fi", "fi", five, http.StatusOK, ""},
		{"just under 5 minutes", "buy", "fi", "fi", five - time.Second, http.StatusOK, ""},
		{"the chooser after 5 minutes", "buy", "fi", "fi", five + time.Second, http.StatusConflict, later},
		{"a different kid on a signed-in buy", "buy", "fi", "wren", inTime, http.StatusConflict, mine},
		{"the bare wall on a signed-in buy", "buy", "fi", "wall", inTime, http.StatusConflict, mine},
		{"a parent on a signed-in buy", "buy", "fi", "parent", inTime, http.StatusOK, ""},
		{"a parent after 5 minutes", "buy", "fi", "parent", time.Hour, http.StatusOK, ""},
		{"the same wall on a buy naming Fi", "buy", "wallFi", "wall", inTime, http.StatusOK, ""},
		{"the same wall on a buy naming nobody", "buy", "wall", "wall", five, http.StatusOK, ""},
		{"the same wall after 5 minutes", "buy", "wallFi", "wall", five + time.Second, http.StatusConflict, later},
		{"another wall on a bare-wall buy", "buy", "wallFi", "wall2", inTime, http.StatusConflict, mine},
		{"Fi signed in on a bare-wall buy naming Fi", "buy", "wallFi", "fi", inTime, http.StatusOK, ""},
		{"Fi signed in on a bare-wall buy naming Fi after 5 minutes", "buy", "wallFi", "fi", five + time.Second, http.StatusConflict, later},
		{"Wren signed in on a bare-wall buy naming Fi", "buy", "wallFi", "wren", inTime, http.StatusConflict, mine},
		{"Fi signed in on a bare-wall buy naming nobody", "buy", "wall", "fi", inTime, http.StatusConflict, mine},
		{"a parent on a bare-wall buy after 5 minutes", "buy", "wallFi", "parent", time.Hour, http.StatusOK, ""},
		{"a write token", "buy", "wall", "service", inTime, http.StatusForbidden, ""},
		{"a read token", "buy", "wall", "reader", inTime, http.StatusForbidden, ""},
		{"a spin by a parent", "spin", "fi", "parent", inTime, http.StatusConflict, spin},
		{"a spin by the chooser", "spin", "fi", "fi", inTime, http.StatusConflict, spin},
		{"a spin by the bare wall", "spin", "wallFi", "wall", inTime, http.StatusConflict, spin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			parent := env.AsParent(t)
			fi, wren := env.Person(t, "Fi"), env.Person(t, "Wren")
			fund(t, parent, 40)
			r := addReward(t, parent, "Ice cream", 25, true)
			wall := env.AsDevice(t)
			clients := map[string]*apitest.Client{}
			sign := func() {
				clients["fi"], clients["wren"], clients["wall2"], clients["parent"] =
					env.AsPerson(t, fi.ID), env.AsPerson(t, wren.ID), env.AsDevice(t), env.AsParent(t)
				clients["service"], clients["reader"] = env.AsService(t, "write"), env.AsService(t, "read")
				clients["wall"] = wall
			}
			sign()
			c, body := clients[tt.chose], wire.RewardChoice{}
			if tt.chose == "wall" || tt.chose == "wallFi" {
				c = wall
			}
			if tt.chose == "wallFi" {
				body.PersonID = ptr(fi.ID)
			}
			path := "/api/v1/rewards/" + itoa(r.ID) + "/buy"
			if tt.kind == "spin" {
				path = "/api/v1/rewards/spin"
			}
			made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, c, http.MethodPost, path, body)).Redemption
			spent := balance(t, parent)
			published := env.Published(t)

			env.Clock.Advance(tt.wait)
			sign()
			// What the reader is told must be what the route then does. The
			// shop's latest choice is the only one a non-parent can read.
			shop := apitest.Do(t, clients[tt.by], http.MethodGet, "/api/v1/rewards", nil)
			canUndo, until := false, (*time.Time)(nil)
			if shop.StatusCode == http.StatusOK {
				last := apitest.Decode[wire.RewardShop](t, shop).LastRedemption
				canUndo, until = last.CanUndo, last.UndoUntil
			}
			resp := apitest.Do(t, clients[tt.by], http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(made.ID), nil)
			ok := tt.status == http.StatusOK
			if canUndo != ok {
				t.Fatalf("canUndo = %v, but the undo answered %d", canUndo, resp.StatusCode)
			}
			if wantUntil := canUndo && tt.by != "parent"; (until != nil) != wantUntil {
				t.Fatalf("undoUntil = %v, want set %v", until, wantUntil)
			}
			if until != nil && !until.Equal(made.At.Add(five)) {
				t.Fatalf("undoUntil = %v, want %v", until, made.At.Add(five))
			}
			if tt.sentence != "" {
				if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
					t.Fatalf("sentence = %q, want %q", got, tt.sentence)
				}
			} else {
				apitest.WantStatus(t, resp, tt.status)
			}
			want := spent
			if ok {
				want = 40
				d := apitest.Decode[wire.Redemption](t, resp)
				if !d.IsRefunded || d.ID != made.ID || d.CanUndo || d.UndoUntil != nil {
					t.Fatalf("redemption = %+v", d)
				}
				if n := countOf(published(), "chores.refunded: chores,stars"); n != 1 {
					t.Fatalf("published %d chores.refunded, want 1", n)
				}
			}
			if got := balance(t, parent); got != want {
				t.Fatalf("balance = %d, want %d", got, want)
			}
			ledger := apitest.Decode[wire.StarLedger](t, apitest.Do(t, clients["parent"], http.MethodGet, "/api/v1/stars/ledger", nil)).Entries
			refunds := 0
			for _, e := range ledger {
				if e.Kind == "refund" {
					refunds++
					if e.Amount != 25 || e.ReversesID == nil {
						t.Fatalf("refund entry = %+v", e)
					}
				}
			}
			if wantRefunds := map[bool]int{true: 1, false: 0}[ok]; refunds != wantRefunds {
				t.Fatalf("%d refund lines, want %d", refunds, wantRefunds)
			}
		})
	}
}

func TestTheBuyAnswerTellsTheBuyerWhetherTheyCanUndo(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	wall := env.AsDevice(t)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	if !made.CanUndo || made.UndoUntil == nil || !made.UndoUntil.Equal(made.At.Add(5*time.Minute)) {
		t.Fatalf("made = %+v", made)
	}
	list := apitest.Decode[wire.Redemptions](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards/redemptions", nil)).Redemptions
	if len(list) != 1 || !list[0].CanUndo || list[0].UndoUntil != nil {
		t.Fatalf("a parent's list = %+v", list)
	}
	back := apitest.Decode[wire.Redemption](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/rewards/redemptions/"+itoa(made.ID)+"/refund", nil))
	if back.CanUndo || back.UndoUntil != nil {
		t.Fatalf("refunded = %+v", back)
	}
}

func TestUndoingTwice(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	kid := env.AsPerson(t, fi.ID)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	path := "/api/v1/rewards/redemptions/" + itoa(made.ID)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, path, nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, path, nil), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, path+"/refund", nil), http.StatusConflict)
	if got := balance(t, parent); got != 40 {
		t.Fatalf("balance = %d, want 40", got)
	}
}

func TestUndoingOnALockedScreen(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	wall := env.AsDevice(t)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	// A parent locks this screen from its own session; the wall itself then takes no change.
	var alex int64
	for _, p := range env.People(t) {
		if p.Role == auth.RoleParent {
			alex = p.ID
			break
		}
	}
	token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, alex)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(made.ID), nil), http.StatusLocked)
}

func TestUndoingAnUnknownChoice(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodDelete, "/api/v1/rewards/redemptions/9999", nil), http.StatusNotFound)
}

// lockedBuffer is a log sink the server and the test both touch.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestTwoUndosAtOnceReturnTheStarsOnce(t *testing.T) {
	t.Parallel()
	var serverLog lockedBuffer
	env := moduletest.New(t, apitest.WithLog(slog.New(slog.NewTextHandler(&serverLog, nil))))
	parent := env.AsParent(t)
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	wall := env.AsDevice(t)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	const racers = 6
	clients := make([]*apitest.Client, racers)
	for i := range clients {
		clients[i] = wall.With("X-Racer", itoa(int64(i)))
	}
	statuses := make([]int, racers)
	bodies := make([][]byte, racers)
	errs := make([]error, racers)
	start := make(chan struct{})
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			<-start
			req, err := http.NewRequestWithContext(t.Context(), http.MethodDelete,
				env.URL+"/api/v1/rewards/redemptions/"+itoa(made.ID), nil)
			if err != nil {
				errs[i] = err
				return
			}
			clients[i].Sign(req)
			resp, err := hc.Do(req)
			if err != nil {
				errs[i] = err
				return
			}
			statuses[i] = resp.StatusCode
			bodies[i], _ = io.ReadAll(resp.Body)
			errs[i] = resp.Body.Close()
		})
	}
	close(start)
	wg.Wait()
	ok := 0
	for i, s := range statuses {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		switch s {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
		default:
			t.Fatalf("statuses = %v, want one 200 and the rest 409\nbody of %d: %s\nserver log:\n%s", statuses, s, bodies[i], serverLog.String())
		}
	}
	if ok != 1 {
		t.Fatalf("%d undos took, want 1: %v\nserver log:\n%s", ok, statuses, serverLog.String())
	}
	if got := balance(t, parent); got != 40 {
		t.Fatalf("balance = %d, want 40", got)
	}
}

func TestTheShopSaysHowFarTheBankIs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	fund(t, parent, 30)
	addReward(t, parent, "Above", 10, false)
	addReward(t, parent, "Equal", 30, false)
	addReward(t, parent, "Below", 45, false)
	shop := func() wire.RewardShop {
		return apitest.Decode[wire.RewardShop](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/rewards", nil))
	}
	steps := []struct {
		name  string
		do    func() // changes the bank
		to    []int  // starsToGo for Above, Equal, Below
		spin  int
		money int
	}{
		{"the bank as it is (the spin costs 20)", func() {}, []int{0, 0, 15}, 0, 30},
		{"after a buy", func() {
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/rewards/"+itoa(shop().Rewards[0].ID)+"/buy", wire.RewardChoice{}), http.StatusOK)
		}, []int{0, 10, 25}, 0, 20},
		{"after an undo", func() {
			list := apitest.Decode[wire.Redemptions](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/rewards/redemptions", nil)).Redemptions
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(list[0].ID), nil), http.StatusOK)
		}, []int{0, 0, 15}, 0, 30},
		{"a bank below the spin", func() { fund(t, parent, -15) }, []int{0, 15, 30}, 5, 15},
	}
	for _, st := range steps {
		st.do()
		got := shop()
		if got.Balance != st.money || got.StarsToSpin != st.spin {
			t.Fatalf("%s: balance %d, starsToSpin %d, want %d and %d", st.name, got.Balance, got.StarsToSpin, st.money, st.spin)
		}
		for i, r := range got.Rewards {
			if r.StarsToGo != st.to[i] {
				t.Fatalf("%s: %s starsToGo = %d, want %d", st.name, r.Title, r.StarsToGo, st.to[i])
			}
		}
	}
}

func TestAProxySignInWithNoPersonCannotUndo(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	env := moduletest.New(t, apitest.WithAuth(func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = secret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	}))
	parent := env.AsParent(t)
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	spent := balance(t, parent)
	proxy := env.Anonymous().With("X-HD-Proxy-Secret", secret).With("X-authentik-username", "nobody-linked").With("X-authentik-groups", "family")
	resp := apitest.Do(t, proxy, http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(made.ID), nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Only the person who chose this can give it back." {
		t.Fatalf("sentence = %q", got)
	}
	if got := balance(t, parent); got != spent {
		t.Fatalf("balance = %d, want %d", got, spent)
	}
}

func TestAGivenBackChoiceSaysSoToTheChooserAtAnyTime(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	kid := env.AsPerson(t, fi.ID)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	path := "/api/v1/rewards/redemptions/" + itoa(made.ID)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, path+"/refund", nil), http.StatusOK)
	env.Clock.Advance(time.Hour)
	resp := apitest.Do(t, env.AsPerson(t, fi.ID), http.MethodDelete, path, nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Those stars were already given back." {
		t.Fatalf("sentence = %q", got)
	}
}

func TestARefundAndAnUndoAtOnceReturnTheStarsOnce(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	kid := env.AsPerson(t, fi.ID)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	path := "/api/v1/rewards/redemptions/" + itoa(made.ID)
	calls := []struct {
		c      *apitest.Client
		method string
		path   string
	}{{kid, http.MethodDelete, path}, {env.AsParent(t), http.MethodPost, path + "/refund"}}
	statuses := make([]int, len(calls))
	errs := make([]error, len(calls))
	start := make(chan struct{})
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	var wg sync.WaitGroup
	for i := range calls {
		wg.Go(func() {
			<-start
			req, err := http.NewRequestWithContext(t.Context(), calls[i].method, env.URL+calls[i].path, nil)
			if err != nil {
				errs[i] = err
				return
			}
			calls[i].c.Sign(req)
			resp, err := hc.Do(req)
			if err != nil {
				errs[i] = err
				return
			}
			statuses[i] = resp.StatusCode
			errs[i] = resp.Body.Close()
		})
	}
	close(start)
	wg.Wait()
	ok := 0
	for i, st := range statuses {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		switch st {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
		default:
			t.Fatalf("statuses = %v", statuses)
		}
	}
	if ok != 1 {
		t.Fatalf("%d took, want 1: %v", ok, statuses)
	}
	if got := balance(t, parent); got != 40 {
		t.Fatalf("balance = %d, want 40", got)
	}
}

func TestUndoingReturnsWhatWasSpentNotTheCostNow(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	fi := env.Person(t, "Fi")
	fund(t, parent, 40)
	r := addReward(t, parent, "Ice cream", 25, false)
	kid := env.AsPerson(t, fi.ID)
	made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, "/api/v1/rewards/"+itoa(r.ID)+"/buy", wire.RewardChoice{})).Redemption
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/rewards/"+itoa(r.ID), wire.RewardInput{Title: "Ice cream", Cost: 10}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(made.ID), nil), http.StatusOK)
	if got := balance(t, parent); got != 40 {
		t.Fatalf("balance = %d, want 40", got)
	}
}

// What a bare wall may undo is what it bought bare. A buy a parent's PIN in
// the header made, one a kid made signed in and then signed out of, and one
// from a wall that has since been removed are not the bare wall's to undo.
func TestAWallCannotUndoWhatWasNotBoughtBare(t *testing.T) {
	t.Parallel()
	const mine = "Only the person who chose this can give it back."
	tests := []struct {
		name string
		// buy makes the purchase and returns the client that undoes it.
		buy    func(t *testing.T, env *apitest.Env, wall *apitest.Client, path string) (id int64, undoer *apitest.Client)
		status int
		// sentence is checked when it is not empty.
		sentence string
	}{
		{"a buy with a parent's PIN in the header, then a bare undo", func(t *testing.T, env *apitest.Env, wall *apitest.Client, path string) (int64, *apitest.Client) {
			alex := env.Person(t, "Alex")
			if err := env.Auth.SetPIN(t.Context(), alex.ID, "1357"); err != nil {
				t.Fatal(err)
			}
			made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall.With(auth.ParentPINHeader, "1357"), http.MethodPost, path, wire.RewardChoice{})).Redemption
			return made.ID, wall
		}, http.StatusConflict, mine},
		{"a kid buys, signs out, and the same screen undoes", func(t *testing.T, env *apitest.Env, wall *apitest.Client, path string) (int64, *apitest.Client) {
			fi := env.Person(t, "Fi")
			token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, fi.ID)
			if err != nil {
				t.Fatal(err)
			}
			kid := wall.With("Accept", "application/json")
			kid.SetCookie(auth.PinCookieName, token)
			made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, kid, http.MethodPost, path, wire.RewardChoice{})).Redemption
			apitest.WantStatus(t, apitest.Do(t, kid, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
			return made.ID, wall
		}, http.StatusConflict, mine},
		{"the wall is removed, then the wall undoes", func(t *testing.T, env *apitest.Env, wall *apitest.Client, path string) (int64, *apitest.Client) {
			made := apitest.Decode[wire.RedemptionResult](t, apitest.Do(t, wall, http.MethodPost, path, wire.RewardChoice{})).Redemption
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete, "/api/v1/devices/"+itoa(wall.DeviceID), nil), http.StatusNoContent)
			return made.ID, wall
		}, http.StatusUnauthorized, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			parent := env.AsParent(t)
			fund(t, parent, 40)
			r := addReward(t, parent, "Ice cream", 25, false)
			wall := env.AsDevice(t)
			id, undoer := tt.buy(t, env, wall, "/api/v1/rewards/"+itoa(r.ID)+"/buy")
			spent := balance(t, parent)
			resp := apitest.Do(t, undoer, http.MethodDelete, "/api/v1/rewards/redemptions/"+itoa(id), nil)
			if tt.sentence != "" {
				if got := apitest.WantProblem(t, resp, tt.status); got != tt.sentence {
					t.Fatalf("sentence = %q, want %q", got, tt.sentence)
				}
			} else {
				apitest.WantStatus(t, resp, tt.status)
			}
			if got := balance(t, parent); got != spent {
				t.Fatalf("balance = %d after a refused undo, want %d", got, spent)
			}
		})
	}
}
