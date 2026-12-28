package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Person is someone in the household.
type Person struct {
	ID      int64
	Name    string
	Initial string
	// Color is a lower-case hex color, such as "#9ec9ff".
	Color string
	// Role is "parent" or "kid".
	Role     string
	Birthday *dates.Date
	// SSOSubject is the name the sign-in proxy reports for this person.
	SSOSubject *string
	// PinHash is the argon2id hash of the PIN, nil when there is none. It
	// never leaves the server.
	PinHash   *string
	SortOrder int
	Active    bool
	// BoardLocked is a parent's say that this person may not arrange their
	// own page.
	BoardLocked bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// HasPin reports whether the person can unlock a screen with a PIN.
func (p Person) HasPin() bool { return p.PinHash != nil }

// SignsInAsParent reports whether the person is an active parent who can
// sign in: with a PIN, or with a sign-in name while proxy sign-in is on.
func (p Person) SignsInAsParent(proxyOn bool) bool {
	return p.Role == "parent" && p.Active && (p.PinHash != nil || (proxyOn && p.SSOSubject != nil))
}

// ErrLastParent is returned when a change would leave the household with no
// active parent who can sign in, while one could before.
var ErrLastParent = errors.New("store: no parent could sign in after that")

// LockParentsTx holds the rows of every parent and of the person also (0 for
// nobody else), in id order, until the transaction ends, and returns them as
// they were. Every change that could take away the last parent who can sign
// in takes it first, so two of them cannot each leave the other's parent as
// the last one. It is ErrNotFound when also is not there.
func (db *DB) LockParentsTx(ctx context.Context, tx Tx, also int64) ([]Person, error) {
	people, err := QueryAll(ctx, tx, "lock the parents", scanPerson, `
		SELECT `+personColumns+` FROM people
		WHERE role = 'parent' OR id = $1
		ORDER BY id FOR UPDATE`, also)
	if err != nil {
		return nil, err
	}
	if also != 0 && !slices.ContainsFunc(people, func(p Person) bool { return p.ID == also }) {
		return nil, fmt.Errorf("store: lock person %d: %w", also, ErrNotFound)
	}
	return people, nil
}

// KeepParentTx is ErrLastParent when before, the rows LockParentsTx
// returned, had a parent who could sign in and the people now have none. A
// household that had none yet (being set up) is not refused.
//
// proxyOn says whether proxy sign-in is on (the caller's config; the store
// reads none). Only then does a sign-in name count as a way in. A host that
// turns proxy sign-in off later, while a parent signs in only by it, leaves
// that parent with the command line (homedashboard pin reset): that is the
// host's doing, and nothing here guards it.
func (db *DB) KeepParentTx(ctx context.Context, tx Tx, before []Person, proxyOn bool) error {
	if !slices.ContainsFunc(before, func(p Person) bool { return p.SignsInAsParent(proxyOn) }) {
		return nil
	}
	left, err := QueryOne(ctx, tx, "look for a parent who can sign in", Value[bool], `
		SELECT EXISTS (
			SELECT 1 FROM people
			WHERE role = 'parent' AND active AND (pin_hash IS NOT NULL OR ($1 AND sso_subject IS NOT NULL))
		) AS left`, proxyOn)
	if err != nil {
		return err
	}
	if !left {
		return ErrLastParent
	}
	return nil
}

// PersonParams is what creating or updating a person takes. The PIN is set
// on its own, with PersonSetPinHashTx.
type PersonParams struct {
	Name       string
	Initial    string
	Color      string
	Role       string
	Birthday   *dates.Date
	SSOSubject *string
	SortOrder  int
	Active     bool
	// BoardLocked keeps the person from arranging their own page.
	BoardLocked bool
	// CreatedAt back-dates a seeded row; zero means the store clock's now.
	// Ignored on update.
	CreatedAt time.Time
}

const personColumns = `id, name, initial, color, role, birthday, sso_subject, pin_hash,
	sort_order, active, board_locked, created_at, updated_at`

func scanPerson(row Row) (Person, error) {
	var p Person
	err := row.Scan(&p.ID, &p.Name, &p.Initial, &p.Color, &p.Role, &p.Birthday, &p.SSOSubject, &p.PinHash,
		&p.SortOrder, &p.Active, &p.BoardLocked, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// PeopleList returns the household in sort order. With activeOnly, people who
// have been set inactive are left out.
func (db *DB) PeopleList(ctx context.Context, activeOnly bool) ([]Person, error) {
	return QueryAll(ctx, db, "list people", scanPerson, `
		SELECT `+personColumns+` FROM people
		WHERE active OR NOT $1
		ORDER BY sort_order, id`, activeOnly)
}

// PeopleListTx is PeopleList read through a transaction, for a check made
// while the transaction holds a lock: a second connection from the pool
// could wait forever behind the ones waiting for that lock.
func (db *DB) PeopleListTx(ctx context.Context, tx Tx) ([]Person, error) {
	return QueryAll(ctx, tx, "list people", scanPerson, `
		SELECT `+personColumns+` FROM people
		ORDER BY sort_order, id`)
}

// PeopleCount returns how many people there are, active or not.
func (db *DB) PeopleCount(ctx context.Context) (int, error) {
	return QueryOne(ctx, db, "count people", Value[int], `SELECT count(*) FROM people`)
}

// PersonGet returns one person, active or not.
func (db *DB) PersonGet(ctx context.Context, id int64) (Person, error) {
	return QueryOne(ctx, db, fmt.Sprintf("get person %d", id), scanPerson,
		`SELECT `+personColumns+` FROM people WHERE id = $1`, id)
}

// PersonGetForUpdateTx reads a person and holds their row until the
// transaction ends, so a role, PIN or active change waits for it.
func (db *DB) PersonGetForUpdateTx(ctx context.Context, tx Tx, id int64) (Person, error) {
	return QueryOne(ctx, tx, fmt.Sprintf("lock person %d", id), scanPerson,
		`SELECT `+personColumns+` FROM people WHERE id = $1 FOR UPDATE`, id)
}

// PersonByName returns the person with exactly this name.
func (db *DB) PersonByName(ctx context.Context, name string) (Person, error) {
	return QueryOne(ctx, db, "get person by name", scanPerson,
		`SELECT `+personColumns+` FROM people WHERE name = $1`, name)
}

// PersonBySSOSubject returns the active person linked to a sign-in name.
func (db *DB) PersonBySSOSubject(ctx context.Context, subject string) (Person, error) {
	return QueryOne(ctx, db, "get person by sso subject", scanPerson,
		`SELECT `+personColumns+` FROM people WHERE sso_subject = $1 AND active`, subject)
}

// PersonCreate adds a person. ErrConflict when the name, the color or the
// SSO subject is taken.
func (db *DB) PersonCreate(ctx context.Context, p PersonParams) (Person, error) {
	return db.personCreate(ctx, db, p)
}

// PersonCreateTx is PersonCreate inside a transaction.
func (db *DB) PersonCreateTx(ctx context.Context, tx Tx, p PersonParams) (Person, error) {
	return db.personCreate(ctx, tx, p)
}

// ParentWithPinTx reports whether an active parent has a PIN: someone who can
// already sign in.
func (db *DB) ParentWithPinTx(ctx context.Context, tx Tx) (bool, error) {
	return QueryOne(ctx, tx, "look for a parent with a PIN", Value[bool],
		`SELECT EXISTS (SELECT 1 FROM people WHERE role = 'parent' AND active AND pin_hash IS NOT NULL)`)
}

func (db *DB) personCreate(ctx context.Context, q Querier, p PersonParams) (Person, error) {
	at := db.timeOr(p.CreatedAt)
	return QueryOne(ctx, q, "create person", scanPerson, `
		INSERT INTO people (name, initial, color, role, birthday, sso_subject, sort_order, active, board_locked, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
		RETURNING `+personColumns,
		p.Name, p.Initial, p.Color, p.Role, p.Birthday, p.SSOSubject, p.SortOrder, p.Active, p.BoardLocked, at)
}

// PersonUpdateTx replaces a person's details inside a transaction, leaving
// the PIN alone.
func (db *DB) PersonUpdateTx(ctx context.Context, tx Tx, id int64, p PersonParams) (Person, error) {
	return db.personUpdate(ctx, tx, id, p)
}

func (db *DB) personUpdate(ctx context.Context, q Querier, id int64, p PersonParams) (Person, error) {
	return QueryOne(ctx, q, fmt.Sprintf("update person %d", id), scanPerson, `
		UPDATE people
		SET name = $2, initial = $3, color = $4, role = $5, birthday = $6, sso_subject = $7,
		    sort_order = $8, active = $9, board_locked = $10, updated_at = $11
		WHERE id = $1
		RETURNING `+personColumns,
		id, p.Name, p.Initial, p.Color, p.Role, p.Birthday, p.SSOSubject, p.SortOrder, p.Active, p.BoardLocked, db.Now())
}

// PersonSetPinHashTx stores a new PIN hash inside a transaction, or clears the
// PIN when hash is nil.
func (db *DB) PersonSetPinHashTx(ctx context.Context, tx Tx, id int64, hash *string) error {
	return db.personSetPinHash(ctx, tx, id, hash)
}

func (db *DB) personSetPinHash(ctx context.Context, q Querier, id int64, hash *string) error {
	return ExecOne(ctx, q, fmt.Sprintf("set pin for person %d", id),
		`UPDATE people SET pin_hash = $2, updated_at = $3 WHERE id = $1`, id, hash, db.Now())
}

// PersonDelete removes a person. ErrReferenced when something that must keep
// its owner (a chore, a task, a goal) still points at them, and
// ErrLastParent when they were the last parent who could sign in (proxyOn as
// for KeepParentTx).
func (db *DB) PersonDelete(ctx context.Context, id int64, proxyOn bool) error {
	return db.InTx(ctx, func(tx Tx) error {
		before, err := db.LockParentsTx(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := ExecOne(ctx, tx, fmt.Sprintf("delete person %d", id), `DELETE FROM people WHERE id = $1`, id); err != nil {
			return err
		}
		// The rows that named the person went with them. A people notice left
		// naming nobody is taken down in the same transaction, so none is ever
		// up with nobody to read it.
		if err := Exec(ctx, tx, "clear people notices left with nobody", `
			UPDATE notices SET cleared_at = $1
			WHERE audience = 'people' AND cleared_at IS NULL
			  AND NOT EXISTS (SELECT 1 FROM notice_people np WHERE np.notice_id = notices.id)`, db.Now()); err != nil {
			return err
		}
		return db.KeepParentTx(ctx, tx, before, proxyOn)
	})
}
