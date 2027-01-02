package store

import (
	"context"
	"fmt"
	"time"
)

// APIToken is a service token for another system. Revoking is soft, and every
// method here sees live tokens only.
type APIToken struct {
	ID   int64
	Name string
	// Scope is "read", "write", "admin" or "homeassistant".
	Scope      string
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

// APITokenParams is what creating a service token takes.
type APITokenParams struct {
	Name  string
	Scope string
	// TokenHash is the SHA-256 of the token.
	TokenHash string
	// CreatedAt is zero for the store clock's now.
	CreatedAt time.Time
}

const apiTokenColumns = `id, name, scope, last_used_at, created_at` //nolint:gosec // G101: column names, not a credential

func scanAPIToken(row Row) (APIToken, error) {
	var t APIToken
	err := row.Scan(&t.ID, &t.Name, &t.Scope, &t.LastUsedAt, &t.CreatedAt)
	return t, err
}

// APITokenList returns the live service tokens by name. The Home Assistant
// link token is not one of them: it has its own place (HouseLinkToken).
func (db *DB) APITokenList(ctx context.Context) ([]APIToken, error) {
	return QueryAll(ctx, db, "list api tokens", scanAPIToken, `
		SELECT `+apiTokenColumns+` FROM api_tokens
		WHERE revoked_at IS NULL AND scope <> '`+ScopeHomeAssistant+`' ORDER BY name, id`)
}

// APITokenByHash returns the live service token with this hash.
func (db *DB) APITokenByHash(ctx context.Context, tokenHash string) (APIToken, error) {
	return QueryOne(ctx, db, "get api token", scanAPIToken, `
		SELECT `+apiTokenColumns+` FROM api_tokens WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
}

// APITokenByID returns the live service token with this id: ErrNotFound once
// it is revoked.
func (db *DB) APITokenByID(ctx context.Context, id int64) (APIToken, error) {
	return QueryOne(ctx, db, fmt.Sprintf("get api token %d", id), scanAPIToken, `
		SELECT `+apiTokenColumns+` FROM api_tokens WHERE id = $1 AND revoked_at IS NULL`, id)
}

// APITokenCreate adds a service token. ErrConflict when a live token has the
// name.
func (db *DB) APITokenCreate(ctx context.Context, p APITokenParams) (APIToken, error) {
	return QueryOne(ctx, db, "create api token", scanAPIToken, `
		INSERT INTO api_tokens (name, token_hash, scope, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING `+apiTokenColumns, p.Name, p.TokenHash, p.Scope, db.timeOr(p.CreatedAt))
}

// APITokenRevoke retires a service token. The Home Assistant link token is
// not found here: HouseLinkTokenRevoke ends it.
func (db *DB) APITokenRevoke(ctx context.Context, id int64) error {
	return ExecOne(ctx, db, fmt.Sprintf("revoke api token %d", id), `
		UPDATE api_tokens SET revoked_at = $2
		WHERE id = $1 AND revoked_at IS NULL AND scope <> '`+ScopeHomeAssistant+`'`, id, db.Now())
}

// APITokenTouch records that a service token was just used.
func (db *DB) APITokenTouch(ctx context.Context, id int64) error {
	return Exec(ctx, db, fmt.Sprintf("touch api token %d", id),
		`UPDATE api_tokens SET last_used_at = $2 WHERE id = $1`, id, db.Now())
}
