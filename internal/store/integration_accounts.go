package store

import (
	"context"
	"fmt"
	"time"
)

// IntegrationAccount is one person's own connection to an outside system
// they authorized. The refresh token is kept sealed; this package never
// opens it.
type IntegrationAccount struct {
	ID       int64
	Key      string
	PersonID int64
	// Sealed is the refresh token as outside.Runtime sealed it.
	Sealed string
	// Scopes is what was granted, joined by spaces.
	Scopes       string
	AuthorizedAt time.Time
	CheckedAt    *time.Time
	OKAt         *time.Time
	// Failure says why the last try failed, "" when it did not.
	Failure  string
	Failures int
	// Label is which account it is, as the system names it: an email
	// address. "" until a run has learned it.
	Label string
	// StandIn is set when the connection was made against a stand-in for the
	// system (MOCK_YNAB_URL). Its token means nothing to the real one.
	StandIn bool
}

const integrationAccountColumns = `id, integration_key, person_id, refresh_token_sealed, scopes, authorized_at,
	checked_at, ok_at, failure, failures, label, stand_in`

func scanIntegrationAccount(row Row) (IntegrationAccount, error) {
	var a IntegrationAccount
	err := row.Scan(&a.ID, &a.Key, &a.PersonID, &a.Sealed, &a.Scopes, &a.AuthorizedAt,
		&a.CheckedAt, &a.OKAt, &a.Failure, &a.Failures, &a.Label, &a.StandIn)
	return a, err
}

// IntegrationAccounts returns the people connected to one outside system,
// or to every one when key is "", in the order they connected.
func (db *DB) IntegrationAccounts(ctx context.Context, key string) ([]IntegrationAccount, error) {
	return QueryAll(ctx, db, "list accounts of integration "+key, scanIntegrationAccount, `
		SELECT `+integrationAccountColumns+` FROM integration_accounts
		WHERE ($1 = '' OR integration_key = $1)
		ORDER BY integration_key, id`, key)
}

// IntegrationAccountSave keeps a person's connection: a new one, or the one
// they had with a new permission. What was known about reaching it is
// forgotten. standIn says it was made against a stand-in for the system.
func (db *DB) IntegrationAccountSave(ctx context.Context, key string, personID int64, sealed, scopes string, standIn bool) (IntegrationAccount, error) {
	return QueryOne(ctx, db, fmt.Sprintf("save account of integration %s for person %d", key, personID),
		scanIntegrationAccount, `
		INSERT INTO integration_accounts
			(integration_key, person_id, refresh_token_sealed, scopes, authorized_at, failure, stand_in, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, '', $6, $5, $5)
		ON CONFLICT (integration_key, person_id) DO UPDATE
		SET refresh_token_sealed = EXCLUDED.refresh_token_sealed, scopes = EXCLUDED.scopes,
		    authorized_at = EXCLUDED.authorized_at, checked_at = NULL, ok_at = NULL, failure = '', failures = 0,
		    stand_in = EXCLUDED.stand_in, updated_at = EXCLUDED.updated_at
		RETURNING `+integrationAccountColumns, key, personID, sealed, scopes, db.Now(), standIn)
}

// IntegrationAccountRotate replaces a connection's sealed refresh token,
// for a system that gives a new one each time the old one is used. It lands
// only while the row still holds replaces, the token the refresh was made
// from: the check is in the UPDATE, so a reconnect or another refresh that
// wrote first is never written over. landed is false then (and when the
// connection is gone), and the caller uses what is stored.
func (db *DB) IntegrationAccountRotate(ctx context.Context, id int64, replaces, sealed string) (landed bool, err error) {
	n, err := ExecCount(ctx, db, fmt.Sprintf("rotate integration account %d", id), `
		UPDATE integration_accounts SET refresh_token_sealed = $3, updated_at = $4
		WHERE id = $1 AND refresh_token_sealed = $2`, id, replaces, sealed, db.Now())
	return n == 1, err
}

// IntegrationAccountGetForUpdateTx reads one connection and holds its row
// until the transaction ends. A refresh runs under it, so two copies of the
// server never both spend a rotating refresh token: the second waits here and
// then reads what the first stored. ErrNotFound when the connection is gone.
func (db *DB) IntegrationAccountGetForUpdateTx(ctx context.Context, tx Tx, id int64) (IntegrationAccount, error) {
	return QueryOne(ctx, tx, fmt.Sprintf("lock integration account %d", id), scanIntegrationAccount,
		`SELECT `+integrationAccountColumns+` FROM integration_accounts WHERE id = $1 FOR UPDATE`, id)
}

// IntegrationAccountRotateTx is IntegrationAccountRotate inside the
// transaction that holds the row.
func (db *DB) IntegrationAccountRotateTx(ctx context.Context, tx Tx, id int64, replaces, sealed string) (landed bool, err error) {
	n, err := ExecCount(ctx, tx, fmt.Sprintf("rotate integration account %d", id), `
		UPDATE integration_accounts SET refresh_token_sealed = $3, updated_at = $4
		WHERE id = $1 AND refresh_token_sealed = $2`, id, replaces, sealed, tx.Now())
	return n == 1, err
}

// IntegrationAccountChecked records an attempt to reach an outside system as
// one person: failure is "" when it answered, and label is whose account it
// turned out to be, "" when the run did not say.
func (db *DB) IntegrationAccountChecked(ctx context.Context, id int64, failure, label string) error {
	if len(label) > 200 {
		label = label[:200]
	}
	if len(failure) > 300 {
		failure = failure[:300]
	}
	return ExecOne(ctx, db, fmt.Sprintf("record check of integration account %d", id), `
		UPDATE integration_accounts
		SET checked_at = $2, ok_at = CASE WHEN $3 = '' THEN $2::timestamptz ELSE ok_at END, failure = $3,
		    failures = CASE WHEN $3 = '' THEN 0 ELSE failures + 1 END,
		    label = CASE WHEN $4 = '' THEN label ELSE $4 END, updated_at = $2
		WHERE id = $1`, id, db.Now(), failure, label)
}

// IntegrationAccountDelete forgets a person's connection, and with it the
// permission they gave. ErrNotFound when they had none.
func (db *DB) IntegrationAccountDelete(ctx context.Context, key string, personID int64) (IntegrationAccount, error) {
	return QueryOne(ctx, db, fmt.Sprintf("delete account of integration %s for person %d", key, personID),
		scanIntegrationAccount, `
		DELETE FROM integration_accounts WHERE integration_key = $1 AND person_id = $2
		RETURNING `+integrationAccountColumns, key, personID)
}

// IntegrationAccountsDeleteOthers forgets every connection to an outside
// system but one person's, for a system one connection serves the household
// for.
func (db *DB) IntegrationAccountsDeleteOthers(ctx context.Context, key string, personID int64) error {
	return Exec(ctx, db, fmt.Sprintf("delete accounts of integration %s but person %d's", key, personID),
		`DELETE FROM integration_accounts WHERE integration_key = $1 AND person_id <> $2`, key, personID)
}

// IntegrationAuthorizationBegin notes that a person has been sent to an
// outside system to give their permission. stateHash is the hash of the
// value that will come back with them, and browserHash the hash of the one
// kept in their browser. Questions that have lapsed are
// thrown away as it goes.
func (db *DB) IntegrationAuthorizationBegin(ctx context.Context, key string, personID int64, stateHash, browserHash string, until time.Time) error {
	now := db.Now()
	if err := Exec(ctx, db, "forget lapsed integration authorizations",
		`DELETE FROM integration_authorizations WHERE valid_until <= $1`, now); err != nil {
		return err
	}
	return Exec(ctx, db, "begin authorization of integration "+key, `
		INSERT INTO integration_authorizations (integration_key, person_id, state_hash, browser_hash, valid_until, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, key, personID, stateHash, browserHash, until, now)
}

// IntegrationAuthorizationTake answers who a returning state belongs to,
// once: the question is thrown away as it is read. ErrNotFound when nobody
// was sent with it, it was for another system, it has lapsed, or the browser
// value does not match the one kept (a missing one never does).
func (db *DB) IntegrationAuthorizationTake(ctx context.Context, key, stateHash, browserHash string) (personID int64, err error) {
	return QueryOne(ctx, db, "take authorization of integration "+key, Value[int64], `
		DELETE FROM integration_authorizations
		WHERE state_hash = $1 AND integration_key = $2 AND valid_until > $3 AND browser_hash = $4
		RETURNING person_id`, stateHash, key, db.Now(), browserHash)
}
