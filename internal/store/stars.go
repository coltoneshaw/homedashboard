package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// StarEntry is one line of the star ledger. The ledger is append-only: an
// earn is taken back with an undo entry that points at it, never by deleting
// it.
type StarEntry struct {
	ID int64
	// Kind is "earn", "undo", "spend", "spin", "refund" or "adjust". Earn and
	// refund add; undo, spend and spin take away; adjust goes either way.
	Kind   string
	Amount int
	// PersonID is who earned it, nil for the family as a whole.
	PersonID *int64
	// Source and SourceRef say what the entry is for, such as "chore" and
	// "12-3-2026-12-14".
	Source    string
	SourceRef string
	Note      string
	// ReversesID is the entry an undo takes back.
	ReversesID *int64
	// CreatedAt is zero on the way in for the store clock's now; seeds set it
	// to back-date.
	CreatedAt time.Time
}

// StarRules is what a job earns and what a spin costs.
type StarRules struct {
	StarsPerWeeklyJob  int
	StarsPerMonthlyJob int
	SpinCost           int
	UpdatedAt          time.Time
}

const starEntryColumns = `id, kind, amount, person_id, source, source_ref, note, reverses_id, created_at`

func scanStarEntry(row pgx.Row) (StarEntry, error) {
	var e StarEntry
	err := row.Scan(&e.ID, &e.Kind, &e.Amount, &e.PersonID, &e.Source, &e.SourceRef, &e.Note, &e.ReversesID, &e.CreatedAt)
	return e, err
}

const starRulesColumns = `stars_per_weekly_job, stars_per_monthly_job, spin_cost, updated_at`

func scanStarRules(row pgx.Row) (StarRules, error) {
	var r StarRules
	err := row.Scan(&r.StarsPerWeeklyJob, &r.StarsPerMonthlyJob, &r.SpinCost, &r.UpdatedAt)
	return r, err
}

// StarsApplyTx inserts a ledger entry and moves star_bank in the same
// transaction. It is the only way anyone writes the ledger. Returns
// ErrInsufficientStars when the bank's CHECK refuses to go below zero; the
// transaction is then spent and the caller must let InTx roll it back.
func (db *DB) StarsApplyTx(ctx context.Context, tx Tx, e StarEntry) (StarEntry, error) {
	// The bank first: its row lock is what makes two spends at once take
	// turns, and the second one then meets the CHECK instead of a stale sum.
	err := exec(ctx, tx.tx, "apply stars", `UPDATE star_bank SET balance = balance + $1 WHERE id = 1`, e.Amount)
	if err != nil {
		return StarEntry{}, err
	}
	return queryOne(ctx, tx.tx, "apply stars", scanStarEntry, `
		INSERT INTO star_ledger (kind, amount, person_id, source, source_ref, note, reverses_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING `+starEntryColumns,
		e.Kind, e.Amount, e.PersonID, e.Source, e.SourceRef, e.Note, e.ReversesID, db.timeOr(e.CreatedAt))
}

// StarsBalance returns how many stars are in the bank.
func (db *DB) StarsBalance(ctx context.Context) (int, error) {
	return queryOne(ctx, db.pool, "star balance", scanValue[int], `SELECT balance FROM star_bank WHERE id = 1`)
}

// StarsRules returns the star rules. The row always exists: the migration
// inserts it.
func (db *DB) StarsRules(ctx context.Context) (StarRules, error) {
	return queryOne(ctx, db.pool, "star rules", scanStarRules,
		`SELECT `+starRulesColumns+` FROM star_rules WHERE id = 1`)
}

// StarsRulesUpdate replaces the star rules.
func (db *DB) StarsRulesUpdate(ctx context.Context, r StarRules) (StarRules, error) {
	return queryOne(ctx, db.pool, "update star rules", scanStarRules, `
		UPDATE star_rules
		SET stars_per_weekly_job = $1, stars_per_monthly_job = $2, spin_cost = $3, updated_at = $4
		WHERE id = 1
		RETURNING `+starRulesColumns,
		r.StarsPerWeeklyJob, r.StarsPerMonthlyJob, r.SpinCost, db.now())
}

// StarsLedgerList returns the newest ledger entries, newest first.
func (db *DB) StarsLedgerList(ctx context.Context, limit int) ([]StarEntry, error) {
	return queryAll(ctx, db.pool, "list star ledger", scanStarEntry, `
		SELECT `+starEntryColumns+` FROM star_ledger
		ORDER BY created_at DESC, id DESC
		LIMIT $1`, limit)
}

// StarsRecentEarns returns the newest earn entries that have not been undone,
// newest first. The star bank's lights are drawn from them.
func (db *DB) StarsRecentEarns(ctx context.Context, limit int) ([]StarEntry, error) {
	return queryAll(ctx, db.pool, "recent star earns", scanStarEntry, `
		SELECT `+starEntryColumns+` FROM star_ledger e
		WHERE e.kind = 'earn'
		  AND NOT EXISTS (SELECT 1 FROM star_ledger u WHERE u.reverses_id = e.id)
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT $1`, limit)
}

// StarsAddedBetween returns the stars jobs added from one instant up to, but
// not including, another: the sum of earn and undo entries.
func (db *DB) StarsAddedBetween(ctx context.Context, from, to time.Time) (int, error) {
	return queryOne(ctx, db.pool, "stars added", scanValue[int], `
		SELECT COALESCE(sum(amount), 0) FROM star_ledger
		WHERE kind IN ('earn', 'undo') AND created_at >= $1 AND created_at < $2`, from, to)
}
