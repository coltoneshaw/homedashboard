package kit

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// rotatingSystem is an outside system whose refresh token is good once: using
// the current one gives a new one, and anything else is refused.
type rotatingSystem struct {
	mu      sync.Mutex
	current string
	issued  int
	// refused counts refreshes that presented a token that was not the
	// current one, as a real provider refuses a spent token.
	refused int
	// arrived and release, when set, hold the next refresh after the system
	// has accepted it and before it answers.
	arrived chan struct{}
	release chan struct{}
}

func (s *rotatingSystem) set(current string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current = current
}

func (s *rotatingSystem) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	s.mu.Lock()
	ok := r.PostForm.Get("refresh_token") == s.current
	var next string
	if ok {
		s.issued++
		next = fmt.Sprintf("refresh-%d", s.issued)
		s.current = next
	}
	arrived, release := s.arrived, s.release
	s.arrived, s.release = nil, nil
	if !ok {
		s.refused++
	}
	s.mu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if arrived != nil {
		close(arrived)
		<-release
	}
	_, _ = fmt.Fprintf(w, `{"access_token":"access-%d","refresh_token":%q,"expires_in":3600}`, s.issued, next)
}

type rotateWorld struct {
	d       home.Deps
	url     string
	address string
	system  *rotatingSystem
	account store.IntegrationAccount
	access  func(t *testing.T) error
}

func newRotateWorld(t *testing.T) *rotateWorld {
	t.Helper()
	system := &rotatingSystem{current: "refresh-0"}
	server := httptest.NewServer(system)
	t.Cleanup(server.Close)
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db, address := storetest.OpenAtWithURL(t, clk)
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	runtime, err := outside.NewRuntime("test", key)
	if err != nil {
		t.Fatal(err)
	}
	d := home.Deps{DB: db, Clock: clk, Outside: runtime}
	person, err := db.PersonCreate(t.Context(), store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := runtime.Seal(whose("ynab", person.ID), outside.NewSecret("refresh-0"))
	if err != nil {
		t.Fatal(err)
	}
	account, err := db.IntegrationAccountSave(t.Context(), "ynab", person.ID, sealed, "read", false)
	if err != nil {
		t.Fatal(err)
	}
	integration := &home.Integration{Key: "ynab", OAuth: &outside.OAuth{TokenURL: server.URL}}
	conn := outside.NewConn("ynab", nil, outside.SecretsOf(map[string]map[string]string{
		"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "shh"},
	}), runtime.Client())
	get := accessFor(d, integration, conn, account.ID)
	w := &rotateWorld{d: d, url: server.URL, address: address, system: system, account: account}
	w.access = func(t *testing.T) error {
		t.Helper()
		_, err := get(t.Context(), true)
		return err
	}
	return w
}

// stored is the refresh token the database holds now, opened.
func (w *rotateWorld) stored(t *testing.T) string {
	t.Helper()
	accounts, err := w.d.DB.IntegrationAccounts(t.Context(), "ynab")
	if err != nil || len(accounts) != 1 {
		t.Fatalf("accounts: %d, %v", len(accounts), err)
	}
	secret, err := w.d.Outside.Open(whose("ynab", w.account.PersonID), accounts[0].Sealed)
	if err != nil {
		t.Fatal(err)
	}
	return secret.Reveal()
}

func TestAReconnectDuringARefreshWaitsForItAndWins(t *testing.T) {
	t.Parallel()
	w := newRotateWorld(t)
	w.system.arrived, w.system.release = make(chan struct{}), make(chan struct{})
	arrived, release := w.system.arrived, w.system.release
	done := make(chan error, 1)
	go func() { done <- w.access(t) }()
	<-arrived

	// The parent connects again while the refresh is out. The row is locked
	// by the refresh, so the reconnect waits for it, then writes over it.
	sealed, err := w.d.Outside.Seal(whose("ynab", w.account.PersonID), outside.NewSecret("grant-2"))
	if err != nil {
		t.Fatal(err)
	}
	saved := make(chan error, 1)
	go func() {
		_, err := w.d.DB.IntegrationAccountSave(t.Context(), "ynab", w.account.PersonID, sealed, "read", false)
		saved <- err
	}()
	select {
	case err := <-saved:
		t.Fatalf("the reconnect did not wait for the refresh: %v", err)
	case <-time.After(200 * time.Millisecond): // real time: the reconnect must still be waiting
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if err := <-saved; err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	if got := w.stored(t); got != "grant-2" {
		t.Fatalf("stored token is %q, want the reconnect's grant-2", got)
	}
	// The next refresh uses the new grant.
	w.system.set("grant-2")
	if err := w.access(t); err != nil {
		t.Fatalf("access after a reconnect: %v", err)
	}
	if got := w.stored(t); got != "refresh-2" {
		t.Fatalf("stored token is %q, want refresh-2", got)
	}
}

func TestTwoRefreshesAtOnceKeepTheNewestToken(t *testing.T) {
	t.Parallel()
	w := newRotateWorld(t)
	const callers = 8
	var wg sync.WaitGroup
	errs := make(chan error, callers)
	for range callers {
		wg.Go(func() { errs <- w.access(t) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("a refresh failed: %v", err)
		}
	}
	w.system.mu.Lock()
	want := w.system.current
	w.system.mu.Unlock()
	if got := w.stored(t); got != want {
		t.Fatalf("stored token is %q, the system's newest is %q", got, want)
	}
}

// twin is a second copy of the server over the same database: its own pool,
// its own runtime (so its own in-process lock and access tokens), the same
// seal key.
func (w *rotateWorld) twin(t *testing.T) (access func(t *testing.T) error, d home.Deps) {
	t.Helper()
	db, err := store.Open(t.Context(), w.address, nil, w.d.Clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	runtime, err := outside.NewRuntime("test", key)
	if err != nil {
		t.Fatal(err)
	}
	d = home.Deps{DB: db, Clock: w.d.Clock, Outside: runtime}
	integration := &home.Integration{Key: "ynab", OAuth: &outside.OAuth{TokenURL: w.url}}
	conn := outside.NewConn("ynab", nil, outside.SecretsOf(map[string]map[string]string{
		"ynab": {"CLIENT_ID": "id", "CLIENT_SECRET": "shh"},
	}), runtime.Client())
	get := accessFor(d, integration, conn, w.account.ID)
	return func(t *testing.T) error {
		t.Helper()
		_, err := get(t.Context(), true)
		return err
	}, d
}

// Two copies of the server refresh the same account at once, again and
// again. The row lock makes the second wait and trade the token the first
// stored, so the system is never shown a spent token, both copies end with a
// working access token, and the row holds the last rotation.
func TestTwoCopiesNeverSpendARefreshTokenTwice(t *testing.T) {
	t.Parallel()
	w := newRotateWorld(t)
	other, _ := w.twin(t)
	const rounds = 6
	var wg sync.WaitGroup
	errs := make(chan error, 2*rounds)
	for range rounds {
		wg.Go(func() { errs <- w.access(t) })
		wg.Go(func() { errs <- other(t) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("a refresh failed: %v", err)
		}
	}
	w.system.mu.Lock()
	want, refused, issued := w.system.current, w.system.refused, w.system.issued
	w.system.mu.Unlock()
	if refused != 0 {
		t.Fatalf("%d refreshes presented a spent token", refused)
	}
	if issued != 2*rounds {
		t.Fatalf("%d token calls, want %d (one per refresh)", issued, 2*rounds)
	}
	if got := w.stored(t); got != want {
		t.Fatalf("stored token is %q, the system's newest is %q", got, want)
	}
}

// A rotation that cannot be saved is saved again once, and when that fails
// too it is held in memory: the next refresh trades the held token, so the
// system is never shown a spent one. The save fails by trigger: in the
// UPDATE, or only when the transaction commits.
func TestARotationThatCannotBeSavedIsRetriedThenHeld(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		deferred bool
		failures int
		// savedAfterFirst: the row holds the rotation after the first refresh.
		savedAfterFirst bool
	}{
		{"update fails once, the retry saves", false, 1, true},
		{"commit fails once, the retry saves", true, 1, true},
		{"update keeps failing, held", false, 2, false},
		{"commit keeps failing, held", true, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newRotateWorld(t)
			ctx := t.Context()
			trigger := `CREATE TRIGGER fail_save BEFORE UPDATE ON integration_accounts
				FOR EACH ROW EXECUTE FUNCTION fail_save()`
			if tt.deferred {
				trigger = `CREATE CONSTRAINT TRIGGER fail_save AFTER UPDATE ON integration_accounts
					DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION fail_save()`
			}
			for _, sql := range []string{
				`CREATE SEQUENCE fail_seq`,
				fmt.Sprintf(`CREATE FUNCTION fail_save() RETURNS trigger LANGUAGE plpgsql AS $$
					BEGIN
						IF nextval('fail_seq') <= %d THEN RAISE EXCEPTION 'save refused'; END IF;
						RETURN NEW;
					END $$`, tt.failures),
				trigger,
			} {
				if err := store.Exec(ctx, w.d.DB, "set up the failing save", sql); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.access(t); err != nil {
				t.Fatalf("first refresh: %v", err)
			}
			if got, want := w.stored(t) == "refresh-1", tt.savedAfterFirst; got != want {
				t.Fatalf("row holds the rotation: %v, want %v (stored %q)", got, want, w.stored(t))
			}
			if err := w.access(t); err != nil {
				t.Fatalf("second refresh: %v", err)
			}
			w.system.mu.Lock()
			refused, issued := w.system.refused, w.system.issued
			w.system.mu.Unlock()
			if refused != 0 || issued != 2 {
				t.Fatalf("refused %d, issued %d: a spent token was shown, or a call was lost", refused, issued)
			}
			if got := w.stored(t); got != "refresh-2" {
				t.Fatalf("stored token is %q, want refresh-2", got)
			}
		})
	}
}
