package store

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Sending notices to phones. A delivery is one notice for one subscription,
// once: the unique key on the two makes writing it again do nothing.

const (
	// pushClaimFor is how long a claimed delivery is held for whoever is
	// sending it.
	pushClaimFor = time.Minute
	// pushSettle is how old a notice is before the reading moves past it. A
	// notice whose transaction ends after one with a higher id would
	// otherwise be skipped; reading one twice does nothing.
	pushSettle = 30 * time.Second
	// A subscription refused pushFailures times in a row, the first of them
	// pushFailedFor ago, is removed.
	pushFailures  = 5
	pushFailedFor = 24 * time.Hour
)

// PushPerson is whose phone it is, with their role as it is now.
type PushPerson struct {
	SubscriptionID int64
	PersonID       int64
	Role           string
}

// PushPeople lists who has a phone that can be sent to: an active person, a
// device that is not revoked, and the key in use now.
func (db *DB) PushPeople(ctx context.Context, vapidID string) ([]PushPerson, error) {
	return QueryAll(ctx, db, "list people with phones", func(r Row) (PushPerson, error) {
		var p PushPerson
		err := r.Scan(&p.SubscriptionID, &p.PersonID, &p.Role)
		return p, err
	}, `
		SELECT s.id, s.person_id, p.role
		FROM push_subscriptions s
		JOIN devices d ON d.id = s.device_id
		JOIN people p ON p.id = s.person_id
		WHERE d.revoked_at IS NULL AND p.active AND s.vapid_id = $1
		ORDER BY s.id`, vapidID)
}

// PushReading is where the reading of notices stands: those above From are
// new, and after them the reading moves to To.
type PushReading struct{ From, To int64 }

// PushReadingNow is where the reading stands now. Ask for it before the
// notices are read.
func (db *DB) PushReadingNow(ctx context.Context) (PushReading, error) {
	return QueryOne(ctx, db, "read where phones are", func(r Row) (PushReading, error) {
		var p PushReading
		err := r.Scan(&p.From, &p.To)
		return p, err
	}, `
		SELECT f.read_to, GREATEST(f.read_to, COALESCE((SELECT max(id) FROM notices WHERE created_at <= $1), 0))
		FROM (SELECT COALESCE((SELECT notices_read_to FROM push_state WHERE id = 1), 0) AS read_to) f`,
		db.Now().Add(-pushSettle))
}

// PushPair is one notice for one subscription.
type PushPair struct{ SubscriptionID, NoticeID int64 }

// PushFanOut writes the deliveries that are not there yet and moves the
// reading, together, and says how many it wrote. A subscription or a notice
// that went away meanwhile is left out.
func (db *DB) PushFanOut(ctx context.Context, to int64, pairs []PushPair) (int, error) {
	subs, notices := make([]int64, len(pairs)), make([]int64, len(pairs))
	for i, p := range pairs {
		subs[i], notices[i] = p.SubscriptionID, p.NoticeID
	}
	now, wrote := db.Now(), 0
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		wrote, err = ExecCount(ctx, tx, "write push deliveries", `
			INSERT INTO push_deliveries (subscription_id, notice_id, next_try_at, created_at, updated_at)
			SELECT s.id, n.id, $3, $3, $3
			FROM unnest($1::bigint[], $2::bigint[]) AS w (subscription_id, notice_id)
			JOIN push_subscriptions s ON s.id = w.subscription_id
			JOIN notices n ON n.id = w.notice_id
			ON CONFLICT (subscription_id, notice_id) DO NOTHING`, subs, notices, now)
		if err != nil {
			return err
		}
		return Exec(ctx, tx, "move where phones are", `
			INSERT INTO push_state (id, notices_read_to, updated_at) VALUES (1, $1, $2)
			ON CONFLICT (id) DO UPDATE
			SET notices_read_to = GREATEST(push_state.notices_read_to, EXCLUDED.notices_read_to), updated_at = EXCLUDED.updated_at`,
			to, now)
	})
	return wrote, err
}

// PushDelivery is one claimed delivery and the phone it goes to.
type PushDelivery struct {
	ID       int64
	NoticeID int64
	// Attempts is how often it was sent before.
	Attempts  int
	CreatedAt time.Time
	PushPerson
	// Phone is the subscription's sealed half.
	Phone   PushSealed
	Service string
	// Live is false when the phone may no longer be sent to: its person is
	// not active, its device is revoked, or it was made with another key.
	Live bool
}

// PushClaim takes the next delivery that is due and holds it for a minute, so
// two servers cannot send the same one. ErrNotFound when none is due.
func (db *DB) PushClaim(ctx context.Context, vapidID string) (*PushDelivery, error) {
	now := db.Now()
	d, err := QueryOne(ctx, db, "claim push delivery", func(r Row) (PushDelivery, error) {
		var d PushDelivery
		err := r.Scan(&d.ID, &d.NoticeID, &d.Attempts, &d.CreatedAt, &d.SubscriptionID, &d.PersonID, &d.Role,
			&d.Phone.ID, &d.Phone.DeviceID, &d.Phone.EndpointSealed, &d.Phone.KeysSealed, &d.Service, &d.Live)
		return d, err
	}, `
		UPDATE push_deliveries q
		SET claimed_until = $2, updated_at = $1
		FROM push_subscriptions s, devices d, people p
		WHERE q.id = (
			SELECT id FROM push_deliveries
			WHERE state = 'waiting' AND next_try_at <= $1 AND (claimed_until IS NULL OR claimed_until <= $1)
			ORDER BY next_try_at, id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		) AND s.id = q.subscription_id AND d.id = s.device_id AND p.id = s.person_id
		RETURNING q.id, q.notice_id, q.attempts, q.created_at, s.id, s.person_id, p.role,
			s.id, s.device_id, s.endpoint_sealed, s.keys_sealed, s.service,
			d.revoked_at IS NULL AND p.active AND s.vapid_id = $3`, now, now.Add(pushClaimFor), vapidID)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// PushSentCounts is how many pushes a subscription was sent in the last hour
// and in the last day.
func (db *DB) PushSentCounts(ctx context.Context, subscriptionID int64) (hour, day int, err error) {
	type counts struct{ hour, day int }
	now := db.Now()
	c, err := QueryOne(ctx, db, "count sent pushes", func(r Row) (counts, error) {
		var c counts
		err := r.Scan(&c.hour, &c.day)
		return c, err
	}, `
		SELECT count(*) FILTER (WHERE sent_at > $2), count(*)
		FROM push_deliveries WHERE subscription_id = $1 AND state = 'sent' AND sent_at > $3`,
		subscriptionID, now.Add(-time.Hour), now.Add(-24*time.Hour))
	return c.hour, c.day, err
}

// PushLeaving keeps the hash of the token a push is about to carry and counts
// the try. ErrNotFound when the delivery is gone: do not send it.
func (db *DB) PushLeaving(ctx context.Context, id int64, tokenHash string) error {
	return ExecOne(ctx, db, "keep push token", `
		UPDATE push_deliveries SET token_hash = $2, token_at = $3, attempts = attempts + 1, updated_at = $3
		WHERE id = $1 AND state = 'waiting'`, id, tokenHash, db.Now())
}

// PushSent says a push was taken by its service, which clears the
// subscription's failures.
func (db *DB) PushSent(ctx context.Context, d *PushDelivery) error {
	now := db.Now()
	return db.InTx(ctx, func(tx Tx) error {
		if err := Exec(ctx, tx, "keep push as sent", `
			UPDATE push_deliveries SET state = 'sent', sent_at = $2, claimed_until = NULL, updated_at = $2 WHERE id = $1`,
			d.ID, now); err != nil {
			return err
		}
		return Exec(ctx, tx, "clear push failures", `
			UPDATE push_subscriptions SET last_sent_at = $3, failures = 0, first_failed_at = NULL
			WHERE id = $1 AND endpoint_sealed = $2`, d.Phone.ID, d.Phone.EndpointSealed, now)
	})
}

// PushAgain puts a delivery back to be sent after wait.
func (db *DB) PushAgain(ctx context.Context, id int64, wait time.Duration) error {
	now := db.Now()
	return Exec(ctx, db, "put push back", `
		UPDATE push_deliveries SET next_try_at = $2, claimed_until = NULL, updated_at = $3 WHERE id = $1`, id, now.Add(wait), now)
}

// PushDropped ends a delivery nobody should be sent any more.
func (db *DB) PushDropped(ctx context.Context, id int64) error {
	return pushEnd(ctx, db, id, "dropped", db.Now())
}

// PushFailed ends a delivery that could not be sent.
func (db *DB) PushFailed(ctx context.Context, id int64) error {
	return pushEnd(ctx, db, id, "failed", db.Now())
}

func pushEnd(ctx context.Context, q Querier, id int64, state string, now time.Time) error {
	return Exec(ctx, q, "end push delivery",
		`UPDATE push_deliveries SET state = $2, claimed_until = NULL, updated_at = $3 WHERE id = $1`, id, state, now)
}

// PushRefused ends a delivery its service refused the subscription for, and
// counts that against the subscription. One refused five times in a row over
// a day is removed, and the count says so.
func (db *DB) PushRefused(ctx context.Context, d *PushDelivery) (removed int, err error) {
	now := db.Now()
	err = db.InTx(ctx, func(tx Tx) error {
		if err := pushEnd(ctx, tx, d.ID, "failed", now); err != nil {
			return err
		}
		if err := Exec(ctx, tx, "count push failure", `
			UPDATE push_subscriptions SET failures = failures + 1, first_failed_at = COALESCE(first_failed_at, $3)
			WHERE id = $1 AND endpoint_sealed = $2`, d.Phone.ID, d.Phone.EndpointSealed, now); err != nil {
			return err
		}
		var err error
		removed, err = ExecCount(ctx, tx, "remove failing push subscription", `
			DELETE FROM push_subscriptions
			WHERE id = $1 AND endpoint_sealed = $2 AND failures >= $3 AND first_failed_at <= $4`,
			d.Phone.ID, d.Phone.EndpointSealed, pushFailures, now.Add(-pushFailedFor))
		return err
	})
	return removed, err
}

// PushGone removes a subscription its service says is over, unless the phone
// was turned on again since the delivery was claimed: then only the delivery
// ends.
func (db *DB) PushGone(ctx context.Context, d *PushDelivery) (removed int, err error) {
	err = db.InTx(ctx, func(tx Tx) error {
		if err := pushEnd(ctx, tx, d.ID, "failed", db.Now()); err != nil {
			return err
		}
		var err error
		removed, err = ExecCount(ctx, tx, "remove ended push subscription",
			`DELETE FROM push_subscriptions WHERE id = $1 AND endpoint_sealed = $2`, d.Phone.ID, d.Phone.EndpointSealed)
		return err
	})
	return removed, err
}

// PushQuiet is when phones are left alone.
type PushQuiet struct{ From, To *dates.TimeOfDay }

// Holds says whether a time of day is in the window, which may pass midnight.
// It is From and up to To, and no window holds nothing.
func (q PushQuiet) Holds(at dates.TimeOfDay) bool {
	if q.From == nil || q.To == nil {
		return false
	}
	from, to, m := q.From.Minutes(), q.To.Minutes(), at.Minutes()
	if from <= to {
		return m >= from && m < to
	}
	return m >= from || m < to
}

// PushQuietHours is the household's window.
func (db *DB) PushQuietHours(ctx context.Context) (PushQuiet, error) {
	return QueryOne(ctx, db, "read push quiet hours", func(r Row) (PushQuiet, error) {
		var q PushQuiet
		err := r.Scan(&q.From, &q.To)
		return q, err
	}, `SELECT push_quiet_from, push_quiet_to FROM household_settings`)
}

// PushFetched is the delivery a phone asks about.
type PushFetched struct {
	NoticeID int64
	PersonID int64
	Role     string
	// Active is whether its person still is.
	Active bool
}

// PushDeliveryByToken is the delivery a token was sent with after since, for
// the device it was sent to and no other. ErrNotFound otherwise.
func (db *DB) PushDeliveryByToken(ctx context.Context, tokenHash string, deviceID int64, since time.Time) (PushFetched, error) {
	return QueryOne(ctx, db, "get push delivery", func(r Row) (PushFetched, error) {
		var f PushFetched
		err := r.Scan(&f.NoticeID, &f.PersonID, &f.Role, &f.Active)
		return f, err
	}, `
		SELECT q.notice_id, s.person_id, p.role, p.active
		FROM push_deliveries q
		JOIN push_subscriptions s ON s.id = q.subscription_id
		JOIN people p ON p.id = s.person_id
		WHERE q.token_hash = $1 AND s.device_id = $2 AND q.token_at > $3`, tokenHash, deviceID, since)
}
