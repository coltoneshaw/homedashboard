package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Notice is one thing the dashboard is telling the family.
type Notice struct {
	ID int64
	// Type is "module.name"; Subject says which thing of that type.
	Type    string
	Subject string
	// Kind is "standing" or "event"; Level is "attention" or "urgent".
	Kind  string
	Level string
	// PersonID is whose it is, or nil for the whole family's.
	PersonID  *int64
	Title     string
	Detail    string
	Count     int
	CreatedAt time.Time
	UpdatedAt time.Time
	ExpiresAt *time.Time
}

// NoticeParams is what a source says when it raises a notice.
type NoticeParams struct {
	Type     string
	Subject  string
	Kind     string
	Level    string
	PersonID *int64
	Title    string
	Detail   string
	Count    int
	// ExpiresAt is when it stops showing by itself, or nil for never.
	ExpiresAt *time.Time
}

const noticeColumns = `id, type, subject, kind, level, person_id, title, detail, count,
	created_at, updated_at, expires_at`

func scanNotice(row pgx.Row) (Notice, error) {
	var n Notice
	err := row.Scan(&n.ID, &n.Type, &n.Subject, &n.Kind, &n.Level, &n.PersonID, &n.Title, &n.Detail,
		&n.Count, &n.CreatedAt, &n.UpdatedAt, &n.ExpiresAt)
	return n, err
}

// NoticeRaise puts a notice up, or changes the one already up for the same
// type, subject and person. It reports whether the notice is new, so a caller
// can tell "the doorbell rang" from "the count went from 2 to 3". A notice
// that expired without being cleared is cleared first, so the new one starts
// fresh. ErrReferenced when the person does not exist.
func (db *DB) NoticeRaise(ctx context.Context, p NoticeParams) (Notice, bool, error) {
	var n Notice
	var isNew bool
	now := db.now()
	err := db.InTx(ctx, func(tx Tx) error {
		err := exec(ctx, tx.tx, "retire expired notice", `
			UPDATE notices SET cleared_at = $4
			WHERE cleared_at IS NULL AND expires_at <= $4
			  AND type = $1 AND subject = $2 AND COALESCE(person_id, 0) = COALESCE($3::bigint, 0)`,
			p.Type, p.Subject, p.PersonID, now)
		if err != nil {
			return err
		}
		// xmax is zero on a row this statement inserted and not on one it
		// changed, which is how one statement says which it did.
		scan := func(row pgx.Row) (Notice, error) {
			var n Notice
			err := row.Scan(&n.ID, &n.Type, &n.Subject, &n.Kind, &n.Level, &n.PersonID, &n.Title, &n.Detail,
				&n.Count, &n.CreatedAt, &n.UpdatedAt, &n.ExpiresAt, &isNew)
			return n, err
		}
		n, err = queryOne(ctx, tx.tx, "raise notice", scan, `
			INSERT INTO notices (type, subject, kind, level, person_id, title, detail, count,
				created_at, updated_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $10)
			ON CONFLICT (type, subject, COALESCE(person_id, 0)) WHERE cleared_at IS NULL
			DO UPDATE SET kind = EXCLUDED.kind, level = EXCLUDED.level, title = EXCLUDED.title,
				detail = EXCLUDED.detail, count = EXCLUDED.count, updated_at = EXCLUDED.updated_at,
				expires_at = EXCLUDED.expires_at
			RETURNING `+noticeColumns+`, (xmax = 0)`,
			p.Type, p.Subject, p.Kind, p.Level, p.PersonID, p.Title, p.Detail, p.Count, now, p.ExpiresAt)
		return err
	})
	if err != nil {
		return Notice{}, false, err
	}
	return n, isNew, nil
}

// NoticeList returns every notice that is up: not cleared and not expired.
// Urgent ones first, then the newest.
func (db *DB) NoticeList(ctx context.Context) ([]Notice, error) {
	return queryAll(ctx, db.pool, "list notices", scanNotice, `
		SELECT `+noticeColumns+` FROM notices
		WHERE cleared_at IS NULL AND (expires_at IS NULL OR expires_at > $1)
		ORDER BY (level = 'urgent') DESC, created_at DESC, id DESC`, db.now())
}

// NoticeClear takes one notice down. ErrNotFound when it is not up.
func (db *DB) NoticeClear(ctx context.Context, id int64) error {
	return execOne(ctx, db.pool, "clear notice",
		`UPDATE notices SET cleared_at = $2 WHERE id = $1 AND cleared_at IS NULL`, id, db.now())
}

// NoticeClearSubject takes down whatever is up for a type and subject, for
// every person, and says how many that was. A source that raised "the garage
// is open" clears it the same way, without having kept an id.
func (db *DB) NoticeClearSubject(ctx context.Context, noticeType, subject string) (int, error) {
	return execCount(ctx, db.pool, "clear notices", `
		UPDATE notices SET cleared_at = $3
		WHERE type = $1 AND subject = $2 AND cleared_at IS NULL`, noticeType, subject, db.now())
}
