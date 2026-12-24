package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
	// Locked is set on a rule its module asked for when it made the thing
	// (kit.Show): the thing is for the parents and no parent can open it.
	Locked bool
}

func scanVisibilityRule(row Row) (VisibilityRule, error) {
	var r VisibilityRule
	err := row.Scan(&r.Thing, &r.Audience, &r.Locked, &r.PersonIDs)
	return r, err
}

// visibilitySelect reads rules with the people each names; a caller adds its
// WHERE between the two halves.
const (
	visibilitySelect = `
		SELECT r.thing, r.audience, r.locked,
		       COALESCE(array_agg(p.person_id ORDER BY p.person_id) FILTER (WHERE p.person_id IS NOT NULL), '{}') AS person_ids
		FROM visibility_rules r
		LEFT JOIN visibility_people p ON p.thing_key = r.thing`
	visibilityGroup = `
		GROUP BY r.thing, r.audience, r.locked
		ORDER BY r.thing`
)

// VisibilityList returns every rule, by thing.
func (db *DB) VisibilityList(ctx context.Context) ([]VisibilityRule, error) {
	return QueryAll(ctx, db, "list visibility rules", scanVisibilityRule, visibilitySelect+visibilityGroup)
}

// VisibilityRulesOf returns the rules on the things named, in or out of a
// transaction. A thing with no rule is left out.
func VisibilityRulesOf(ctx context.Context, q Querier, things []string) ([]VisibilityRule, error) {
	return QueryAll(ctx, q, "read visibility rules", scanVisibilityRule,
		visibilitySelect+`
		WHERE r.thing = ANY($1)`+visibilityGroup, things)
}

// VisibilityPut sets the rule for a thing, replacing the one it had. The
// people named are kept only for AudiencePeople. ErrReferenced when one of
// them does not exist, and ErrLocked when the thing's rule is locked and the
// new one is not for the parents.
func (db *DB) VisibilityPut(ctx context.Context, rule VisibilityRule) error {
	return db.InTx(ctx, func(tx Tx) error {
		if rule.Audience != AudienceParents {
			if err := refuseLocked(ctx, tx, rule.Thing); err != nil {
				return err
			}
		}
		return putRule(ctx, tx, db.Now(), rule)
	})
}

// refuseLocked is ErrLocked when the thing's rule is locked. It holds the
// rule's row for the rest of the transaction.
func refuseLocked(ctx context.Context, tx Tx, thing string) error {
	locked, err := QueryOne(ctx, tx, "read visibility lock", scanBool, `
		SELECT locked FROM visibility_rules WHERE thing = $1 FOR UPDATE`, thing)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil
	case err != nil:
		return err
	case locked:
		return fmt.Errorf("store: rule on %q: %w: %w", thing, ErrLocked, ErrConflict)
	}
	return nil
}

func scanBool(row Row) (bool, error) {
	var b bool
	err := row.Scan(&b)
	return b, err
}

// putRule is VisibilityPut inside a transaction someone else holds. A rule
// it replaces keeps its lock.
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

// VisibilityShowTx writes the rule a module asks for when it makes a thing
// (kit.Show), inside the module's own transaction, so the rule and the
// thing's row are kept or lost together. It never replaces a rule:
// ErrConflict when the thing has one. Every person named must be in the
// family now (active): ErrReferenced otherwise. Locked needs AudienceParents.
func VisibilityShowTx(ctx context.Context, tx Tx, rule VisibilityRule) error {
	err := Exec(ctx, tx, "show visibility rule", `
		INSERT INTO visibility_rules (thing, audience, locked, updated_at) VALUES ($1, $2, $3, $4)`,
		rule.Thing, rule.Audience, rule.Locked, tx.Now())
	if err != nil || rule.Audience != AudiencePeople {
		return err
	}
	ids := slices.Compact(slices.Sorted(slices.Values(rule.PersonIDs)))
	n, err := ExecCount(ctx, tx, "show visibility people", `
		INSERT INTO visibility_people (thing_key, person_id)
		SELECT $1, id FROM people WHERE id = ANY($2) AND active`, rule.Thing, ids)
	if err != nil {
		return err
	}
	if n != len(ids) {
		return fmt.Errorf("store: show %q: a person named is not in the family: %w", rule.Thing, ErrReferenced)
	}
	return nil
}

// VisibilityForgetTx drops a thing's rule, locked or not, inside the
// transaction its module removes the thing in (kit.Forget). No rule is fine.
func VisibilityForgetTx(ctx context.Context, tx Tx, thing string) error {
	return dropRule(ctx, tx, thing)
}

// dropRule forgets a thing's rule inside a transaction; no rule is fine.
func dropRule(ctx context.Context, tx Tx, thing string) error {
	return Exec(ctx, tx, "drop visibility rule", `DELETE FROM visibility_rules WHERE thing = $1`, thing)
}

// VisibilityDelete forgets the rule for a thing, so it is seen by whoever its
// module says by default. ErrNotFound when it had none, and ErrLocked when
// its rule is locked: the default could be wider than the parents.
func (db *DB) VisibilityDelete(ctx context.Context, thing string) error {
	return db.InTx(ctx, func(tx Tx) error {
		if err := refuseLocked(ctx, tx, thing); err != nil {
			return err
		}
		return ExecOne(ctx, tx, "delete visibility rule", `DELETE FROM visibility_rules WHERE thing = $1`, thing)
	})
}
