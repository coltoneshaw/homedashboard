package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// APIToken is a service token for another system. Revoking is soft, and every
// method here sees live tokens only.
type APIToken struct {
	ID   int64
	Name string
	// Scope is "read", "write" or "admin".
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

func scanAPIToken(row pgx.Row) (APIToken, error) {
	var t APIToken
	err := row.Scan(&t.ID, &t.Name, &t.Scope, &t.LastUsedAt, &t.CreatedAt)
	return t, err
}

// APITokenList returns the live service tokens by name.
func (db *DB) APITokenList(ctx context.Context) ([]APIToken, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT `+apiTokenColumns+` FROM api_tokens WHERE revoked_at IS NULL ORDER BY name, id`)
	if err != nil {
		return nil, fmt.Errorf("store: list api tokens: %w", pgErr(err))
	}
	tokens, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (APIToken, error) { return scanAPIToken(row) })
	if err != nil {
		return nil, fmt.Errorf("store: list api tokens: %w", pgErr(err))
	}
	return tokens, nil
}

// APITokenByHash returns the live service token with this hash.
func (db *DB) APITokenByHash(ctx context.Context, tokenHash string) (APIToken, error) {
	t, err := scanAPIToken(db.pool.QueryRow(ctx, `
		SELECT `+apiTokenColumns+` FROM api_tokens WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash))
	if err != nil {
		return APIToken{}, fmt.Errorf("store: get api token: %w", pgErr(err))
	}
	return t, nil
}

// APITokenCreate adds a service token. ErrConflict when a live token has the
// name.
func (db *DB) APITokenCreate(ctx context.Context, p APITokenParams) (APIToken, error) {
	t, err := scanAPIToken(db.pool.QueryRow(ctx, `
		INSERT INTO api_tokens (name, token_hash, scope, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING `+apiTokenColumns, p.Name, p.TokenHash, p.Scope, db.timeOr(p.CreatedAt)))
	if err != nil {
		return APIToken{}, fmt.Errorf("store: create api token: %w", pgErr(err))
	}
	return t, nil
}

// APITokenRevoke retires a service token.
func (db *DB) APITokenRevoke(ctx context.Context, id int64) error {
	tag, err := db.pool.Exec(ctx,
		`UPDATE api_tokens SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`, id, db.now())
	if err != nil {
		return fmt.Errorf("store: revoke api token %d: %w", id, pgErr(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: revoke api token %d: %w", id, ErrNotFound)
	}
	return nil
}

// APITokenTouch records that a service token was just used.
func (db *DB) APITokenTouch(ctx context.Context, id int64) error {
	if _, err := db.pool.Exec(ctx, `UPDATE api_tokens SET last_used_at = $2 WHERE id = $1`, id, db.now()); err != nil {
		return fmt.Errorf("store: touch api token %d: %w", id, pgErr(err))
	}
	return nil
}
