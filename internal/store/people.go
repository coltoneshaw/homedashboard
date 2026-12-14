package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Person is someone in the household.
type Person struct {
	ID      int64
	Name    string
	Initial string
	// Color is a lower-case hex colour, such as "#9ec9ff".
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
	CreatedAt time.Time
	UpdatedAt time.Time
}

// HasPin reports whether the person can unlock a screen with a PIN.
func (p Person) HasPin() bool { return p.PinHash != nil }

// PersonParams is what creating or updating a person takes. The PIN is set
// on its own, with PersonSetPinHash.
type PersonParams struct {
	Name       string
	Initial    string
	Color      string
	Role       string
	Birthday   *dates.Date
	SSOSubject *string
	SortOrder  int
	Active     bool
	// CreatedAt back-dates a seeded row; zero means the store clock's now.
	// Ignored on update.
	CreatedAt time.Time
}

const personColumns = `id, name, initial, color, role, birthday, sso_subject, pin_hash,
	sort_order, active, created_at, updated_at`

func scanPerson(row pgx.Row) (Person, error) {
	var p Person
	err := row.Scan(&p.ID, &p.Name, &p.Initial, &p.Color, &p.Role, &p.Birthday, &p.SSOSubject, &p.PinHash,
		&p.SortOrder, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// PeopleList returns the household in sort order. With activeOnly, people who
// have been set inactive are left out.
func (db *DB) PeopleList(ctx context.Context, activeOnly bool) ([]Person, error) {
	rows, err := db.pool.Query(ctx, `
		SELECT `+personColumns+` FROM people
		WHERE active OR NOT $1
		ORDER BY sort_order, id`, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("store: list people: %w", pgErr(err))
	}
	people, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Person, error) { return scanPerson(row) })
	if err != nil {
		return nil, fmt.Errorf("store: list people: %w", pgErr(err))
	}
	return people, nil
}

// PeopleCount returns how many people there are, active or not.
func (db *DB) PeopleCount(ctx context.Context) (int, error) {
	var n int
	if err := db.pool.QueryRow(ctx, `SELECT count(*) FROM people`).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count people: %w", pgErr(err))
	}
	return n, nil
}

// PersonGet returns one person, active or not.
func (db *DB) PersonGet(ctx context.Context, id int64) (Person, error) {
	p, err := scanPerson(db.pool.QueryRow(ctx, `SELECT `+personColumns+` FROM people WHERE id = $1`, id))
	if err != nil {
		return Person{}, fmt.Errorf("store: get person %d: %w", id, pgErr(err))
	}
	return p, nil
}

// PersonByName returns the person with exactly this name.
func (db *DB) PersonByName(ctx context.Context, name string) (Person, error) {
	p, err := scanPerson(db.pool.QueryRow(ctx, `SELECT `+personColumns+` FROM people WHERE name = $1`, name))
	if err != nil {
		return Person{}, fmt.Errorf("store: get person by name: %w", pgErr(err))
	}
	return p, nil
}

// PersonBySSOSubject returns the active person linked to a sign-in name.
func (db *DB) PersonBySSOSubject(ctx context.Context, subject string) (Person, error) {
	p, err := scanPerson(db.pool.QueryRow(ctx,
		`SELECT `+personColumns+` FROM people WHERE sso_subject = $1 AND active`, subject))
	if err != nil {
		return Person{}, fmt.Errorf("store: get person by sso subject: %w", pgErr(err))
	}
	return p, nil
}

// PersonCreate adds a person. ErrConflict when the name or the SSO subject is
// taken.
func (db *DB) PersonCreate(ctx context.Context, p PersonParams) (Person, error) {
	at := db.timeOr(p.CreatedAt)
	person, err := scanPerson(db.pool.QueryRow(ctx, `
		INSERT INTO people (name, initial, color, role, birthday, sso_subject, sort_order, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		RETURNING `+personColumns,
		p.Name, p.Initial, p.Color, p.Role, p.Birthday, p.SSOSubject, p.SortOrder, p.Active, at))
	if err != nil {
		return Person{}, fmt.Errorf("store: create person: %w", pgErr(err))
	}
	return person, nil
}

// PersonUpdate replaces a person's details, leaving the PIN alone.
func (db *DB) PersonUpdate(ctx context.Context, id int64, p PersonParams) (Person, error) {
	person, err := scanPerson(db.pool.QueryRow(ctx, `
		UPDATE people
		SET name = $2, initial = $3, color = $4, role = $5, birthday = $6, sso_subject = $7,
		    sort_order = $8, active = $9, updated_at = $10
		WHERE id = $1
		RETURNING `+personColumns,
		id, p.Name, p.Initial, p.Color, p.Role, p.Birthday, p.SSOSubject, p.SortOrder, p.Active, db.now()))
	if err != nil {
		return Person{}, fmt.Errorf("store: update person %d: %w", id, pgErr(err))
	}
	return person, nil
}

// PersonSetPinHash stores a new PIN hash, or clears the PIN when hash is nil.
func (db *DB) PersonSetPinHash(ctx context.Context, id int64, hash *string) error {
	tag, err := db.pool.Exec(ctx, `UPDATE people SET pin_hash = $2, updated_at = $3 WHERE id = $1`, id, hash, db.now())
	if err != nil {
		return fmt.Errorf("store: set pin for person %d: %w", id, pgErr(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: set pin for person %d: %w", id, ErrNotFound)
	}
	return nil
}

// PersonDelete removes a person. ErrReferenced when something that must keep
// its owner (a chore, a task, a goal) still points at them.
func (db *DB) PersonDelete(ctx context.Context, id int64) error {
	tag, err := db.pool.Exec(ctx, `DELETE FROM people WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("store: delete person %d: %w", id, pgErr(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: delete person %d: %w", id, ErrNotFound)
	}
	return nil
}
