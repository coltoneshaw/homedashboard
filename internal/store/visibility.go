package store

import (
	"context"
	"time"
)

// The values of VisibilityRule.Audience.
const (
	AudienceEveryone = "everyone"
	AudiencePeople   = "people"
	AudienceParents  = "parents"
)

// AudiencePerson is the audience of a person log entry that is for the person
// it is about and the parents, and nobody else.
const AudiencePerson = "person"

// VisibilityRule says who besides the parents may see one thing.
type VisibilityRule struct {
	// Thing is the id its module gives it: "c-groceries", "money.categories".
	Thing string
	// Audience is one of the Audience constants.
	Audience string
	// PersonIDs are who is named, for AudiencePeople; empty otherwise.
	PersonIDs []int64
}

func scanVisibilityRule(row Row) (VisibilityRule, error) {
	var r VisibilityRule
	err := row.Scan(&r.Thing, &r.Audience, &r.PersonIDs)
	return r, err
}

// VisibilityList returns every rule, by thing.
func (db *DB) VisibilityList(ctx context.Context) ([]VisibilityRule, error) {
	return QueryAll(ctx, db, "list visibility rules", scanVisibilityRule, `
		SELECT r.thing, r.audience,
		       COALESCE(array_agg(p.person_id ORDER BY p.person_id) FILTER (WHERE p.person_id IS NOT NULL), '{}') AS person_ids
		FROM visibility_rules r
		LEFT JOIN visibility_people p ON p.thing_key = r.thing
		GROUP BY r.thing, r.audience
		ORDER BY r.thing`)
}

// VisibilityPut sets the rule for a thing, replacing the one it had. The
// people named are kept only for AudiencePeople. ErrReferenced when one of
// them does not exist.
func (db *DB) VisibilityPut(ctx context.Context, rule VisibilityRule) error {
	return db.InTx(ctx, func(tx Tx) error { return putRule(ctx, tx, db.Now(), rule) })
}

// putRule is VisibilityPut inside a transaction someone else holds.
func putRule(ctx context.Context, tx Tx, now time.Time, rule VisibilityRule) error {
	err := Exec(ctx, tx, "put visibility rule", `
		INSERT INTO visibility_rules (thing, audience, updated_at) VALUES ($1, $2, $3)
		ON CONFLICT (thing) DO UPDATE SET audience = EXCLUDED.audience, updated_at = EXCLUDED.updated_at`,
		rule.Thing, rule.Audience, now)
	if err != nil {
		return err
	}
	err = Exec(ctx, tx, "clear visibility people", `DELETE FROM visibility_people WHERE thing_key = $1`, rule.Thing)
	if err != nil || rule.Audience != AudiencePeople {
		return err
	}
	for _, id := range rule.PersonIDs {
		err := Exec(ctx, tx, "put visibility person", `
			INSERT INTO visibility_people (thing_key, person_id) VALUES ($1, $2)
			ON CONFLICT (thing_key, person_id) DO NOTHING`, rule.Thing, id)
		if err != nil {
			return err
		}
	}
	return nil
}

// dropRule forgets a thing's rule inside a transaction; no rule is fine.
func dropRule(ctx context.Context, tx Tx, thing string) error {
	return Exec(ctx, tx, "drop visibility rule", `DELETE FROM visibility_rules WHERE thing = $1`, thing)
}

// VisibilityDelete forgets the rule for a thing, so it is seen by whoever its
// module says by default. ErrNotFound when it had none.
func (db *DB) VisibilityDelete(ctx context.Context, thing string) error {
	return ExecOne(ctx, db, "delete visibility rule", `DELETE FROM visibility_rules WHERE thing = $1`, thing)
}
