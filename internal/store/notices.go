package store

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// NoticeReader is who is reading notices: a parent, or a person signed in as
// themselves, or neither (the bare wall, a token that is not an admin's). It
// is the one question "may this reader see this notice": the list, the
// dismiss routes, the live stream and the face counts all ask it.
type NoticeReader struct {
	// Parent is true for a parent (auth.Principal.Parent).
	Parent bool
	// PersonID is the signed-in person when the reader is a person, else 0.
	PersonID int64
}

// ParentReader reads every notice: for the server's own jobs and for a
// webhook, which a parent sets up.
var ParentReader = NoticeReader{Parent: true}

// SeesAudience says whether the reader may see a notice of an audience. people
// are the active people it names. A parent sees all; a people notice is seen
// by whoever it names and by no one else, and one that names nobody (all of
// them gone or inactive) is a parent's alone: it can never read as
// everyone's.
func (r NoticeReader) SeesAudience(audience string, people []int64) bool {
	switch audience {
	case AudienceEveryone:
		return true
	case AudiencePeople:
		return r.Parent || (r.PersonID > 0 && slices.Contains(people, r.PersonID))
	default:
		return r.Parent
	}
}

// Sees says whether the reader may see a notice.
func (r NoticeReader) Sees(n *Notice) bool { return r.SeesAudience(n.Audience, n.People) }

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
	PersonID *int64
	Title    string
	Detail   string
	Count    int
	// Audience is who may be told: AudienceEveryone, AudienceParents or
	// AudiencePeople.
	Audience string
	// People are the active people a people notice names, sorted. Empty for
	// the other audiences.
	People    []int64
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
	// Audience is AudienceEveryone (also when empty), AudienceParents or
	// AudiencePeople.
	Audience string
	// People are who a people notice is for: at least one, any order. Only
	// with AudiencePeople.
	People []int64
	// ExpiresAt is when it stops showing by itself, or nil for never.
	ExpiresAt *time.Time
}

const noticeColumns = `id, type, subject, kind, level, person_id, title, detail, count, audience,
	created_at, updated_at, expires_at,
	COALESCE((SELECT array_agg(np.person_id ORDER BY np.person_id) FROM notice_people np
		JOIN people p ON p.id = np.person_id WHERE np.notice_id = notices.id AND p.active), '{}')`

func scanNotice(row Row) (Notice, error) {
	var n Notice
	err := row.Scan(&n.ID, &n.Type, &n.Subject, &n.Kind, &n.Level, &n.PersonID, &n.Title, &n.Detail,
		&n.Count, &n.Audience, &n.CreatedAt, &n.UpdatedAt, &n.ExpiresAt, &n.People)
	return n, err
}

// peopleKey names a people notice's set: the ids sorted and joined, empty
// for any other audience. The same set again is the same notice.
func peopleKey(p *NoticeParams) (key string, ids []int64, err error) {
	if p.Audience != AudiencePeople {
		if len(p.People) > 0 {
			return "", nil, errors.New("store: raise notice: people only with the people audience")
		}
		return "", nil, nil
	}
	ids = slices.Clone(p.People)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 || ids[0] < 1 {
		return "", nil, errors.New("store: raise notice: a people notice names at least one person")
	}
	if p.PersonID != nil && !slices.Contains(ids, *p.PersonID) {
		return "", nil, errors.New("store: raise notice: a people notice about a person names that person")
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, ","), ids, nil
}

// NoticeRaise puts a notice up, or changes the one already up for the same
// type, subject, person, audience and (for people) set of people. It reports
// whether the notice is new, so a caller
// can tell "the doorbell rang" from "the count went from 2 to 3". A notice
// that expired without being cleared is cleared first, so the new one starts
// fresh. ErrReferenced when a person does not exist.
func (db *DB) NoticeRaise(ctx context.Context, p NoticeParams) (Notice, bool, error) {
	var n Notice
	var isNew bool
	now := db.Now()
	if p.Audience == "" {
		p.Audience = AudienceEveryone
	}
	key, ids, err := peopleKey(&p)
	if err != nil {
		return Notice{}, false, err
	}
	err = db.InTx(ctx, func(tx Tx) error {
		err := Exec(ctx, tx, "retire expired notice", `
			UPDATE notices SET cleared_at = $4
			WHERE cleared_at IS NULL AND expires_at <= $4
			  AND type = $1 AND subject = $2 AND COALESCE(person_id, 0) = COALESCE($3::bigint, 0)
			  AND audience = $5 AND people_key = $6`,
			p.Type, p.Subject, p.PersonID, now, p.Audience, key)
		if err != nil {
			return err
		}
		// xmax is zero on a row this statement inserted and not on one it
		// changed, which is how one statement says which it did.
		type raised struct {
			id    int64
			isNew bool
		}
		r, err := QueryOne(ctx, tx, "raise notice", func(row Row) (raised, error) {
			var r raised
			err := row.Scan(&r.id, &r.isNew)
			return r, err
		}, `
			INSERT INTO notices (type, subject, kind, level, person_id, title, detail, count,
				audience, people_key, created_at, updated_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $11, $12, $9, $9, $10)
			ON CONFLICT (type, subject, COALESCE(person_id, 0), audience, people_key) WHERE cleared_at IS NULL
			DO UPDATE SET kind = EXCLUDED.kind, level = EXCLUDED.level, title = EXCLUDED.title,
				detail = EXCLUDED.detail, count = EXCLUDED.count, updated_at = EXCLUDED.updated_at,
				expires_at = EXCLUDED.expires_at
			RETURNING id, (xmax = 0)`,
			p.Type, p.Subject, p.Kind, p.Level, p.PersonID, p.Title, p.Detail, p.Count, now, p.ExpiresAt, p.Audience, key)
		if err != nil {
			return err
		}
		isNew = r.isNew
		if len(ids) > 0 {
			if err := Exec(ctx, tx, "name a notice's people", `
				INSERT INTO notice_people (notice_id, person_id)
				SELECT $1, unnest($2::bigint[]) ON CONFLICT DO NOTHING`, r.id, ids); err != nil {
				return err
			}
		}
		n, err = QueryOne(ctx, tx, "read raised notice", scanNotice,
			`SELECT `+noticeColumns+` FROM notices WHERE id = $1`, r.id)
		return err
	})
	if err != nil {
		return Notice{}, false, err
	}
	return n, isNew, nil
}

// noticesUp is every notice that is up, urgent first then newest, with the
// people each names. Who may read them is NoticeReader.Sees, applied by the
// caller of this: one rule, in Go.
func noticesUp(ctx context.Context, q Querier, now time.Time, where string, args ...any) ([]Notice, error) {
	return QueryAll(ctx, q, "list notices", scanNotice, `
		SELECT `+noticeColumns+` FROM notices
		WHERE cleared_at IS NULL AND (expires_at IS NULL OR expires_at > $1)`+where+`
		ORDER BY (level = 'urgent') DESC, created_at DESC, id DESC`, append([]any{now}, args...)...)
}

// NoticeList returns every notice that is up and the reader may see: not
// cleared and not expired, and what NoticeReader.Sees allows. Urgent ones
// first, then the newest.
func (db *DB) NoticeList(ctx context.Context, r NoticeReader) ([]Notice, error) {
	all, err := noticesUp(ctx, db, db.Now(), "")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(n Notice) bool { return !r.Sees(&n) }), nil
}

// NoticeClear takes one notice down and returns it. ErrNotFound when it is not
// up, and for a reader who may not see it: they get the answer an unknown id
// gets.
func (db *DB) NoticeClear(ctx context.Context, id int64, r NoticeReader) (Notice, error) {
	var out Notice
	err := db.InTx(ctx, func(tx Tx) error {
		up, err := noticesUp(ctx, tx, db.Now(), " AND id = $2", id)
		if err != nil {
			return err
		}
		if len(up) == 0 || !r.Sees(&up[0]) {
			return ErrNotFound
		}
		out = up[0]
		return ExecOne(ctx, tx, "clear notice", `UPDATE notices SET cleared_at = $2 WHERE id = $1 AND cleared_at IS NULL`, id, db.Now())
	})
	return out, err
}

// NoticeClearSubject takes down whatever is up for a type and subject, for
// every person, that the reader may see, and returns what it took down. A
// source that raised "the garage is open" clears it the same way, without
// having kept an id. A reader clears only what they could read.
func (db *DB) NoticeClearSubject(ctx context.Context, noticeType, subject string, r NoticeReader) ([]Notice, error) {
	var out []Notice
	err := db.InTx(ctx, func(tx Tx) error {
		up, err := noticesUp(ctx, tx, db.Now(), " AND type = $2 AND subject = $3", noticeType, subject)
		if err != nil {
			return err
		}
		up = slices.DeleteFunc(up, func(n Notice) bool { return !r.Sees(&n) })
		ids := make([]int64, len(up))
		for i := range up {
			ids[i] = up[i].ID
		}
		out = up
		return Exec(ctx, tx, "clear notices", `UPDATE notices SET cleared_at = $2 WHERE id = ANY($1::bigint[])`, ids, db.Now())
	})
	return out, err
}
