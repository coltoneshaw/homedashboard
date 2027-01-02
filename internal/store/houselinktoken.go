package store

import (
	"context"
	"time"
)

// ScopeHomeAssistant is the scope of the Home Assistant link token
// (docs/house-link.md section 19). The schema holds at most one live.
const ScopeHomeAssistant = "homeassistant"

// houseLinkTokenName is the link token's name. It never meets an ordinary
// token's: the schema keeps their names apart.
const houseLinkTokenName = "Home Assistant"

// HouseLinkToken is the live Home Assistant link token, never its secret.
type HouseLinkToken struct {
	ID int64
	// CreatedBy is the parent who made it; nil when the person is gone or
	// the household's sign-in named nobody.
	CreatedBy  *int64
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

const houseLinkTokenColumns = `id, created_by_id, last_used_at, created_at` //nolint:gosec // G101: column names, not a credential

func scanHouseLinkToken(row Row) (HouseLinkToken, error) {
	var t HouseLinkToken
	err := row.Scan(&t.ID, &t.CreatedBy, &t.LastUsedAt, &t.CreatedAt)
	return t, err
}

// HouseLinkTokenGet returns the live link token: ErrNotFound when there is
// none.
func (db *DB) HouseLinkTokenGet(ctx context.Context) (HouseLinkToken, error) {
	return QueryOne(ctx, db, "get house link token", scanHouseLinkToken, `
		SELECT `+houseLinkTokenColumns+` FROM api_tokens
		WHERE scope = '`+ScopeHomeAssistant+`' AND revoked_at IS NULL`)
}

// HouseLinkTokenReplace revokes the live link token, if there is one, and
// adds a new one with this hash, in one transaction. replaced says whether
// one was revoked. Two at once: one of them is ErrConflict.
func (db *DB) HouseLinkTokenReplace(ctx context.Context, tokenHash string, createdBy *int64) (t HouseLinkToken, replaced bool, err error) {
	err = db.InTx(ctx, func(tx Tx) error {
		n, err := ExecCount(ctx, tx, "revoke house link token", `
			UPDATE api_tokens SET revoked_at = $1
			WHERE scope = '`+ScopeHomeAssistant+`' AND revoked_at IS NULL`, db.Now())
		if err != nil {
			return err
		}
		replaced = n > 0
		t, err = QueryOne(ctx, tx, "create house link token", scanHouseLinkToken, `
			INSERT INTO api_tokens (name, token_hash, scope, created_by_id, created_at)
			VALUES ($1, $2, '`+ScopeHomeAssistant+`', $3, $4)
			RETURNING `+houseLinkTokenColumns, houseLinkTokenName, tokenHash, createdBy, db.Now())
		return err
	})
	return t, replaced, err
}

// HouseLinkTokenRevoke ends the live link token: ErrNotFound when there is
// none.
func (db *DB) HouseLinkTokenRevoke(ctx context.Context) error {
	return ExecOne(ctx, db, "revoke house link token", `
		UPDATE api_tokens SET revoked_at = $1
		WHERE scope = '`+ScopeHomeAssistant+`' AND revoked_at IS NULL`, db.Now())
}
