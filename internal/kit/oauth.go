package kit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	// authorizeFor is how long a parent has to come back from the system
	// they were sent to.
	authorizeFor = 10 * time.Minute
	// accessMargin is how long before an access token runs out it stops
	// being used.
	accessMargin = time.Minute
)

// AuthorizeCallback is the address an outside system sends a person back to
// once they have answered. It is what is registered with the system as the
// redirect address, what Authorize sends and what Admin shows a parent to
// register: one function for all three.
func AuthorizeCallback(d home.Deps, key string) string {
	return d.PublicURL + "/api/v1/integrations/" + key + "/authorize/callback"
}

// whose names the owner a sealed permission is bound to.
func whose(key string, personID int64) string {
	return key + ":" + strconv.FormatInt(personID, 10)
}

func stateHash(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

// Authorize begins connecting a person to an outside system that takes
// OAuth, and returns the address to send them to. The state that will come
// back with them is kept as a hash, for ten minutes, and is good once. So is
// a second value, which the caller puts in the browser that asked (as a
// cookie) and which must come back with it: a link finished from another
// browser connects nothing.
// outside.ErrNotConfigured when the integration is not set up or does not
// take OAuth.
func Authorize(ctx context.Context, d home.Deps, key string, personID int64) (address, browser string, err error) {
	integration, ok := IntegrationOf(d, key)
	if !ok || integration.OAuth == nil {
		return "", "", fmt.Errorf("kit: authorize %s: it is not connected this way: %w", key, outside.ErrNotConfigured)
	}
	kept, err := d.DB.Integration(ctx, key)
	if err != nil {
		return "", "", fmt.Errorf("kit: authorize %s: %w", key, err)
	}
	secrets, err := resolvedSecrets(ctx, d, &integration)
	if err != nil {
		return "", "", err
	}
	if env, fields := IntegrationMissing(d, &integration, secrets, IntegrationSettings(&integration, kept.Settings)); len(env)+len(fields) > 0 {
		return "", "", fmt.Errorf("kit: authorize %s: it is not set up: %w", key, outside.ErrNotConfigured)
	}
	state, err := randomValue()
	if err != nil {
		return "", "", fmt.Errorf("kit: authorize %s: %w", key, err)
	}
	browser, err = randomValue()
	if err != nil {
		return "", "", fmt.Errorf("kit: authorize %s: %w", key, err)
	}
	if err := d.DB.IntegrationAuthorizationBegin(ctx, key, personID, stateHash(state), stateHash(browser), d.Clock.Now().Add(authorizeFor)); err != nil {
		return "", "", fmt.Errorf("kit: authorize %s: %w", key, err)
	}
	clientID, _ := secrets.Get(key, "CLIENT_ID")
	return d.Outside.Routed(integration.OAuth.AuthorizeURL(clientID, AuthorizeCallback(d, key), state)), browser, nil
}

// standInFor says whether a connection made now is made against a stand-in:
// the sign-in address of the system is rerouted.
func standInFor(d home.Deps, integration home.Integration) bool {
	return d.Outside.Rerouted(integration.OAuth.AuthorizeURL(outside.Secret{}, "", ""))
}

// randomValue is 32 random bytes, written so they can travel in an address
// or a cookie.
func randomValue() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// Authorized finishes what Authorize began: the person came back with a
// state and a code. The code is traded for tokens, the lasting one is
// sealed and kept as that person's connection, and Admin is told. The error
// is store.ErrNotFound for a state nobody was sent with (or one that has
// lapsed or been used, or for a browser that is not the one that began: the
// value Authorize gave back must come with it), outside.ErrRevoked when the system gave no lasting
// permission, or the failure to reach it.
func Authorized(ctx context.Context, d home.Deps, key, state, browser, code string) error {
	integration, ok := IntegrationOf(d, key)
	if !ok || integration.OAuth == nil {
		return fmt.Errorf("kit: authorized %s: it is not connected this way: %w", key, outside.ErrNotConfigured)
	}
	personID, err := d.DB.IntegrationAuthorizationTake(ctx, key, stateHash(state), stateHash(browser))
	if err != nil {
		return fmt.Errorf("kit: authorized %s: %w", key, err)
	}
	secrets, err := resolvedSecrets(ctx, d, &integration)
	if err != nil {
		return err
	}
	clientID, _ := secrets.Get(key, "CLIENT_ID")
	clientSecret, _ := secrets.Get(key, "CLIENT_SECRET")
	token, err := d.Outside.Client().Exchange(ctx, integration.OAuth, clientID, clientSecret, AuthorizeCallback(d, key), code)
	if err != nil {
		return fmt.Errorf("kit: authorized %s: %w", key, err)
	}
	if !token.Refresh.IsSet() {
		return fmt.Errorf("kit: authorized %s: no lasting permission came back: %w", key, outside.ErrRevoked)
	}
	sealed, err := d.Outside.Seal(whose(key, personID), token.Refresh)
	if err != nil {
		return fmt.Errorf("kit: authorized %s: %w", key, err)
	}
	scopes := token.Scope
	if scopes == "" {
		scopes = integration.OAuth.Scope()
	}
	account, err := d.DB.IntegrationAccountSave(ctx, key, personID, sealed, scopes, standInFor(d, integration))
	if err != nil {
		return fmt.Errorf("kit: authorized %s: %w", key, err)
	}
	// The permission is kept from here: the module hears of it whatever a
	// step after this one does.
	defer Changed(ctx, d, key)
	// A replacement held from the old grant must not override this one.
	unlock := d.Outside.LockAccount(account.ID)
	d.Outside.DropRotated(account.ID)
	unlock()
	if integration.OAuth.Shared {
		if err := d.DB.IntegrationAccountsDeleteOthers(ctx, key, personID); err != nil {
			return fmt.Errorf("kit: authorized %s: %w", key, err)
		}
	}
	d.Outside.HoldAccess(account.ID, token.Access, d.Clock.Now().Add(token.Lasts-accessMargin))
	d.Bus.Publish(ctx, events.Event{Type: "integration.changed", Topics: []string{integrationsTopic}})
	return nil
}

// Disconnect forgets a person's connection to an outside system, and with
// it the permission they gave. store.ErrNotFound when they had none.
func Disconnect(ctx context.Context, d home.Deps, key string, personID int64) error {
	account, err := d.DB.IntegrationAccountDelete(ctx, key, personID)
	if err != nil {
		return fmt.Errorf("kit: disconnect %s: %w", key, err)
	}
	unlock := d.Outside.LockAccount(account.ID)
	d.Outside.DropRotated(account.ID)
	unlock()
	d.Outside.DropAccess(account.ID)
	topics := []string{integrationsTopic}
	if integration, ok := IntegrationOf(d, key); ok && integration.Module != "" {
		// What the module shows from that person's account is stale.
		topics = append(topics, integration.Module)
	}
	Changed(ctx, d, key)
	d.Bus.Publish(ctx, events.Event{Type: "integration.changed", Topics: topics})
	return nil
}

// accessFor is how a connection gets one account's access token: the one in
// hand while it lasts, otherwise a new one bought with the refresh token.
// When the system hands back a new refresh token it replaces the old one.
func accessFor(
	d home.Deps, integration *home.Integration, base *outside.Conn, accountID int64,
) func(ctx context.Context, fresh bool) (outside.Secret, error) {
	return func(ctx context.Context, fresh bool) (outside.Secret, error) {
		now := d.Clock.Now()
		if !fresh {
			if token, ok := d.Outside.Access(accountID, now); ok {
				return token, nil
			}
		}
		// One refresh per account at a time: the refresh token may be single
		// use, and the replacement must be saved before the next caller reads it.
		unlock := d.Outside.LockAccount(accountID)
		defer unlock()
		if !fresh {
			// Another caller may have refreshed while this one waited.
			if token, ok := d.Outside.Access(accountID, d.Clock.Now()); ok {
				return token, nil
			}
		}
		token, err := refreshOnce(ctx, d, integration, base, accountID)
		if err != nil {
			return outside.Secret{}, err
		}
		d.Outside.HoldAccess(accountID, token.Access, now.Add(token.Lasts-accessMargin))
		return token.Access, nil
	}
}

const (
	// refreshTimeout bounds the token call, from the moment the account's
	// row is held, so a slow token server cannot hold the lock for long.
	refreshTimeout = 15 * time.Second
	// lockWait bounds the wait for the row on its own (SET LOCAL
	// lock_timeout), so a copy that queued behind a slow holder still has
	// the whole refreshTimeout for its own call.
	lockWait = "20s"
	// rescueTimeout bounds the one more save of a rotation after the
	// transaction failed.
	rescueTimeout = 5 * time.Second
)

// refreshOnce reads the account's stored refresh token and trades it, in one
// transaction under the account row's lock: another copy of the server that
// refreshes the same account waits for the commit and then trades the token
// this one stored, never the spent one.
//
// When the holder's call fails or times out, its transaction rolls back and
// the row is unchanged: the waiter then gets the lock and trades the same
// stored token. If the system had in fact accepted the lost call, that token
// is spent and the waiter sees it refused: the connection then needs a parent.
func refreshOnce(
	ctx context.Context, d home.Deps, integration *home.Integration, base *outside.Conn, accountID int64,
) (outside.Token, error) {
	key := integration.Key
	var r refreshed
	err := d.DB.InTx(ctx, func(tx store.Tx) error {
		return refreshLocked(ctx, d, tx, integration, base, accountID, &r)
	})
	switch {
	case err == nil:
		if r.traded {
			d.Outside.DropRotated(accountID)
		}
		return r.token, nil
	case r.traded && r.pending != "":
		// The old token is spent and the save failed. Try once more on its
		// own short context (the refresh's may be at its deadline): it lands
		// only over the value the trade began from, so it is safe.
		rescue, cancel := context.WithTimeout(context.WithoutCancel(ctx), rescueTimeout)
		defer cancel()
		if _, saveErr := d.DB.IntegrationAccountRotate(rescue, accountID, r.stored, r.pending); saveErr == nil {
			// Saved, or the row had changed meanwhile (a reconnect, or the
			// commit had landed after all): nothing to hold.
			d.Outside.DropRotated(accountID)
			return r.token, nil
		}
		// Keep the new one in memory for the next refresh, and still give
		// back the access token that was just bought.
		d.Outside.HoldRotated(accountID, r.stored, r.pending)
		if d.Log != nil {
			Log(ctx, d.Log).Error("a rotated refresh token could not be saved; holding it in memory",
				"integration", key, "account", accountID)
		}
		return r.token, nil
	}
	return r.token, err
}

// refreshed is what one refresh learned, kept outside its transaction so a
// failed commit can still hold the replacement token.
type refreshed struct {
	token outside.Token
	// stored is the sealed token the trade began from.
	stored string
	// pending is the sealed replacement the system gave, "" when none.
	pending string
	// traded: the system answered.
	traded bool
}

// refreshLocked is refreshOnce's work inside the transaction.
func refreshLocked(
	ctx context.Context, d home.Deps, tx store.Tx, integration *home.Integration, base *outside.Conn,
	accountID int64, r *refreshed,
) error {
	key, oauth := integration.Key, integration.OAuth
	// The wait for the row is bounded on its own; the token call's bound
	// starts once the row is held.
	if err := store.Exec(ctx, tx, "bound the wait for an account row", "SET LOCAL lock_timeout = '"+lockWait+"'"); err != nil {
		return fmt.Errorf("kit: token for %s: %w", key, err)
	}
	account, err := d.DB.IntegrationAccountGetForUpdateTx(ctx, tx, accountID)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("kit: token for %s: the connection is gone: %w", key, outside.ErrRevoked)
	}
	if err != nil {
		return fmt.Errorf("kit: token for %s: %w", key, err)
	}
	if account.StandIn != standInFor(d, *integration) {
		// A stand-in's token is no use to the real system, and a real
		// one is never sent to a stand-in: connect again.
		return fmt.Errorf("kit: token for %s: the connection was made against another server: %w", key, outside.ErrRevoked)
	}
	owner := whose(key, account.PersonID)
	r.stored = account.Sealed
	sealedNow := r.stored
	if held, ok := d.Outside.Rotated(accountID, r.stored); ok {
		// A replacement that could not be saved last time.
		sealedNow = held
	}
	refresh, err := d.Outside.Open(owner, sealedNow)
	if err != nil {
		return fmt.Errorf("kit: token for %s: %w", key, err)
	}
	callCtx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()
	r.token, err = base.HTTP.Refresh(callCtx, oauth, base.Secret("CLIENT_ID"), base.Secret("CLIENT_SECRET"), refresh)
	if err != nil {
		return fmt.Errorf("kit: token for %s: %w", key, err)
	}
	r.traded = true
	next := sealedNow
	if r.token.Refresh.IsSet() && r.token.Refresh.Reveal() != refresh.Reveal() {
		if next, err = d.Outside.Seal(owner, r.token.Refresh); err != nil {
			return fmt.Errorf("kit: token for %s: %w", key, err)
		}
	} else if sealedNow == r.stored {
		return nil
	}
	// The old token is spent. It is saved only over the value it was read
	// from, under the row's lock.
	r.pending = next
	landed, err := d.DB.IntegrationAccountRotateTx(ctx, tx, accountID, r.stored, next)
	if err != nil {
		return fmt.Errorf("kit: token for %s: %w", key, err)
	}
	if !landed {
		// Cannot happen: the row is held, so nothing else wrote it since it
		// was read. Refuse rather than assume.
		r.pending = ""
		return fmt.Errorf("kit: token for %s: the stored token changed under the lock: %w", key, outside.ErrUnreachable)
	}
	return nil
}

// Why a parent cannot connect an account yet, as Admin says it.
const (
	// CannotConnectNoSealKey means the server has no INTEGRATIONS_SEAL_KEY,
	// so the permission could not be kept.
	CannotConnectNoSealKey = "no_seal_key"
	// CannotConnectNoPublicURL means PUBLIC_URL is not set, so there is no
	// address for the system to send the person back to.
	CannotConnectNoPublicURL = "no_public_url"
	// CannotConnectNotHTTPS means the system takes only an https redirect
	// address and PUBLIC_URL is not one.
	CannotConnectNotHTTPS = "public_url_not_https"
	// CannotConnectMissingClient means the client id or the client secret is
	// neither in the environment nor typed.
	CannotConnectMissingClient = "missing_client"
)

// OAuthHelp is what a parent needs to connect an account of an OAuth
// integration: the redirect address to register at the other system (empty
// when PUBLIC_URL is not set, so none can be built), whether connecting can
// work now, and if not the first reason, one of the CannotConnect values.
// secrets is ResolvedSecrets' answer. The redirect address is given even
// when connecting cannot work, so it can be registered first.
func OAuthHelp(d home.Deps, i *home.Integration, secrets outside.Secrets) (redirect string, can bool, because string) {
	if i.OAuth == nil {
		return "", false, ""
	}
	if d.PublicURL != "" {
		redirect = AuthorizeCallback(d, i.Key)
	}
	_, hasID := secrets.Get(i.Key, "CLIENT_ID")
	_, hasSecret := secrets.Get(i.Key, "CLIENT_SECRET")
	switch {
	case !d.Outside.CanSeal():
		because = CannotConnectNoSealKey
	case d.PublicURL == "":
		because = CannotConnectNoPublicURL
	case i.OAuth.NeedsHTTPS && !httpsOrLocal(d.PublicURL):
		because = CannotConnectNotHTTPS
	case !hasID || !hasSecret:
		because = CannotConnectMissingClient
	}
	return redirect, because == "", because
}

// httpsOrLocal is whether an address is https, or is this machine, which
// the systems that ask for https let through.
func httpsOrLocal(address string) bool {
	if strings.HasPrefix(address, "https://") {
		return true
	}
	u, err := url.Parse(address)
	if err != nil {
		return false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}
