package contacts

import (
	"context"
	"errors"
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
	group         *string
	relatedTo     *int64
	asTheir       *string
	likes         *string
	allergies     *string
	giftListID    *int64
	dates         []dateRow
}

// contactColumns never names the private part: it is in contact_details,
// read only by getDetails.
const contactColumns = `id, name, who, is_parents_only, contact_group, related_to_id, as_their, likes, allergies, gift_list_id`

func scanContact(row store.Row) (contactRow, error) {
	var c contactRow
	err := row.Scan(&c.id, &c.name, &c.who, &c.isParentsOnly, &c.group, &c.relatedTo, &c.asTheir, &c.likes, &c.allergies, &c.giftListID)
	return c, err
}

// detailsRow is a contact's private part, for the parents alone. A field
// is nil when it is empty.
type detailsRow struct {
	phone, email, address, notes *string
}

func (d *detailsRow) empty() bool {
	return d.phone == nil && d.email == nil && d.address == nil && d.notes == nil
}

const detailsColumns = `phone, email, address, notes`

func scanDetails(row store.Row) (detailsRow, error) {
	var d detailsRow
	err := row.Scan(&d.phone, &d.email, &d.address, &d.notes)
	return d, err
}

// getDetails is a contact's private part, empty when it has none. Only a
// read for a parent calls it.
func getDetails(ctx context.Context, q store.Querier, id int64) (detailsRow, error) {
	d, err := store.QueryOne(ctx, q, "get a contact's details", scanDetails,
		`SELECT `+detailsColumns+` FROM contact_details WHERE contact_id = $1`, id)
	if errors.Is(err, store.ErrNotFound) {
		return detailsRow{}, nil
	}
	return d, err
}

// saveDetails puts a contact's whole private part in place of the one it
// had; an empty part removes the row. It is store.ErrNotFound for a
// contact that is not there.
func saveDetails(ctx context.Context, tx store.Tx, id int64, d *detailsRow, at time.Time) error {
	if err := store.ExecOne(ctx, tx, "touch a contact",
		`UPDATE contacts SET updated_at = $2 WHERE id = $1`, id, at); err != nil {
		return err
	}
	if d.empty() {
		return store.Exec(ctx, tx, "clear a contact's details",
			`DELETE FROM contact_details WHERE contact_id = $1`, id)
	}
	return store.Exec(ctx, tx, "save a contact's details", `
		INSERT INTO contact_details (contact_id, phone, email, address, notes, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (contact_id) DO UPDATE SET
			phone = EXCLUDED.phone, email = EXCLUDED.email, address = EXCLUDED.address,
			notes = EXCLUDED.notes, updated_at = EXCLUDED.updated_at`,
		id, d.phone, d.email, d.address, d.notes, at)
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
	group         *string
	relatedTo     *int64
	asTheir       *string
	likes         *string
	allergies     *string
	addedBy       int64
	dates         []dateRow
}

// insertContact keeps a new contact and its dates, and returns its id.
func insertContact(ctx context.Context, tx store.Tx, c *newContact, at time.Time) (int64, error) {
	id, err := store.QueryOne(ctx, tx, "add a contact", scanID, `
		INSERT INTO contacts (name, who, is_parents_only, added_by_id, created_at, updated_at,
			contact_group, related_to_id, as_their, likes, allergies)
		VALUES ($1, $2, $3, NULLIF($4, 0), $5, $5, $6, $7, $8, $9, $10)
		RETURNING id`, c.name, c.who, c.isParentsOnly, c.addedBy, at,
		c.group, c.relatedTo, c.asTheir, c.likes, c.allergies)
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
	group         *string
	clearGroup    bool
	relatedTo     *int64
	clearRelated  bool
	asTheir       *string
	clearAsTheir  bool
	likes         *string
	clearLikes    bool
	allergies     *string
	clearAllergy  bool
}

// updateContact changes a contact, or is store.ErrNotFound.
func updateContact(ctx context.Context, q store.Querier, id int64, c *contactChange, at time.Time) error {
	return store.ExecOne(ctx, q, "change a contact", `
		UPDATE contacts SET
			name = coalesce($2, name),
			who = CASE WHEN $4 THEN NULL ELSE coalesce($3, who) END,
			is_parents_only = coalesce($5, is_parents_only),
			updated_at = $6,
			contact_group = CASE WHEN $8 THEN NULL ELSE coalesce($7, contact_group) END,
			related_to_id = CASE WHEN $10 THEN NULL ELSE coalesce($9, related_to_id) END,
			as_their = CASE WHEN $12 THEN NULL ELSE coalesce($11, as_their) END,
			likes = CASE WHEN $14 THEN NULL ELSE coalesce($13, likes) END,
			allergies = CASE WHEN $16 THEN NULL ELSE coalesce($15, allergies) END
		WHERE id = $1`, id, c.name, c.who, c.clearWho, c.isParentsOnly, at,
		c.group, c.clearGroup, c.relatedTo, c.clearRelated, c.asTheir, c.clearAsTheir,
		c.likes, c.clearLikes, c.allergies, c.clearAllergy)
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

// contactsAmong is the contacts of ids that are there, without their dates.
func contactsAmong(ctx context.Context, q store.Querier, ids []int64) ([]contactRow, error) {
	return store.QueryAll(ctx, q, "contacts among", scanContact,
		`SELECT `+contactColumns+` FROM contacts WHERE id = ANY($1::bigint[]) ORDER BY id`, ids)
}

// setGiftList links a contact to its gift list, once: ErrNotFound when the
// contact is gone or already has one.
func setGiftList(ctx context.Context, tx store.Tx, id, listID int64) error {
	return store.ExecOne(ctx, tx, "link a contact's gift list",
		`UPDATE contacts SET gift_list_id = $2 WHERE id = $1 AND gift_list_id IS NULL`, id, listID)
}

// lockContact reads a contact and holds its row until the tx ends, so two
// first ideas do not make two lists.
func lockContact(ctx context.Context, tx store.Tx, id int64) (contactRow, error) {
	return store.QueryOne(ctx, tx, "lock a contact", scanContact,
		`SELECT `+contactColumns+` FROM contacts WHERE id = $1 FOR UPDATE`, id)
}
