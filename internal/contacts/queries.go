package contacts

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// contactRow is a contact as the table keeps it, with its dates.
type contactRow struct {
	id            int64
	name          string
	who           *string
	isParentsOnly bool
	dates         []dateRow
}

const contactColumns = `id, name, who, is_parents_only`

func scanContact(row store.Row) (contactRow, error) {
	var c contactRow
	err := row.Scan(&c.id, &c.name, &c.who, &c.isParentsOnly)
	return c, err
}

// dateRow is one of a contact's dates. year is nil when it is not known.
type dateRow struct {
	id, contactID int64
	kind          string
	label         *string
	month, day    int
	year          *int
}

const dateColumns = `id, contact_id, kind, label, month, day, year`

func scanDate(row store.Row) (dateRow, error) {
	var d dateRow
	err := row.Scan(&d.id, &d.contactID, &d.kind, &d.label, &d.month, &d.day, &d.year)
	return d, err
}

func scanID(row store.Row) (int64, error) { return store.Value[int64](row) }

// listContacts is every contact with its dates, by name.
func listContacts(ctx context.Context, q store.Querier) ([]contactRow, error) {
	rows, err := store.QueryAll(ctx, q, "list contacts", scanContact,
		`SELECT `+contactColumns+` FROM contacts ORDER BY name, id`)
	if err != nil {
		return nil, err
	}
	all, err := store.QueryAll(ctx, q, "list contact dates", scanDate,
		`SELECT `+dateColumns+` FROM contact_dates ORDER BY contact_id, month, day, id`)
	if err != nil {
		return nil, err
	}
	byContact := make(map[int64][]dateRow, len(rows))
	for _, d := range all {
		byContact[d.contactID] = append(byContact[d.contactID], d)
	}
	for i := range rows {
		rows[i].dates = byContact[rows[i].id]
	}
	return rows, nil
}

// getContact is one contact with its dates, or store.ErrNotFound.
func getContact(ctx context.Context, q store.Querier, id int64) (contactRow, error) {
	c, err := store.QueryOne(ctx, q, "get a contact", scanContact,
		`SELECT `+contactColumns+` FROM contacts WHERE id = $1`, id)
	if err != nil {
		return contactRow{}, err
	}
	c.dates, err = store.QueryAll(ctx, q, "list a contact's dates", scanDate,
		`SELECT `+dateColumns+` FROM contact_dates WHERE contact_id = $1 ORDER BY month, day, id`, id)
	return c, err
}

// newContact is what a parent adds.
type newContact struct {
	name          string
	who           *string
	isParentsOnly bool
	addedBy       int64
	dates         []dateRow
}

// insertContact keeps a new contact and its dates, and returns its id.
func insertContact(ctx context.Context, tx store.Tx, c *newContact, at time.Time) (int64, error) {
	id, err := store.QueryOne(ctx, tx, "add a contact", scanID, `
		INSERT INTO contacts (name, who, is_parents_only, added_by_id, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4, 0), $5, $5)
		RETURNING id`, c.name, c.who, c.isParentsOnly, c.addedBy, at)
	if err != nil {
		return 0, err
	}
	if err := insertDates(ctx, tx, id, c.dates, at); err != nil {
		return 0, err
	}
	return id, nil
}

// contactChange is a change to a contact: each field that is set is kept.
type contactChange struct {
	name          *string
	who           *string
	clearWho      bool
	isParentsOnly *bool
}

// updateContact changes a contact, or is store.ErrNotFound.
func updateContact(ctx context.Context, q store.Querier, id int64, c *contactChange, at time.Time) error {
	return store.ExecOne(ctx, q, "change a contact", `
		UPDATE contacts SET
			name = coalesce($2, name),
			who = CASE WHEN $4 THEN NULL ELSE coalesce($3, who) END,
			is_parents_only = coalesce($5, is_parents_only),
			updated_at = $6
		WHERE id = $1`, id, c.name, c.who, c.clearWho, c.isParentsOnly, at)
}

// replaceDates puts a contact's whole list of dates in place of the one it
// had, or is store.ErrNotFound for a contact that is not there.
func replaceDates(ctx context.Context, tx store.Tx, id int64, dates []dateRow, at time.Time) error {
	if err := store.ExecOne(ctx, tx, "touch a contact",
		`UPDATE contacts SET updated_at = $2 WHERE id = $1`, id, at); err != nil {
		return err
	}
	if err := store.Exec(ctx, tx, "clear a contact's dates",
		`DELETE FROM contact_dates WHERE contact_id = $1`, id); err != nil {
		return err
	}
	return insertDates(ctx, tx, id, dates, at)
}

func insertDates(ctx context.Context, tx store.Tx, id int64, dates []dateRow, at time.Time) error {
	for i := range dates {
		d := &dates[i]
		if err := store.Exec(ctx, tx, "add a contact date", `
			INSERT INTO contact_dates (contact_id, kind, label, month, day, year, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, id, d.kind, d.label, d.month, d.day, d.year, at); err != nil {
			return fmt.Errorf("contacts: date %d: %w", i+1, err)
		}
	}
	return nil
}

// deleteContact removes a contact and its dates, or is store.ErrNotFound.
func deleteContact(ctx context.Context, q store.Querier, id int64) error {
	return store.ExecOne(ctx, q, "remove a contact", `DELETE FROM contacts WHERE id = $1`, id)
}
