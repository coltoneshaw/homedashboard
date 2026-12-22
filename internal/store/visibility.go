package store

import "context"

// The values of VisibilityRule.Audience.
const (
	AudienceEveryone = "everyone"
	AudiencePeople   = "people"
	AudienceParents  = "parents"
)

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
	return db.InTx(ctx, func(tx Tx) error { return VisibilityPutTx(ctx, tx, rule) })
}

// VisibilityPutTx is VisibilityPut inside a transaction the caller owns, so a
// new thing and its first rule commit together. A Tx carries no clock, so the
// rule is stamped with the transaction's own now(), which is what the column
// holds when nothing else is said.
func VisibilityPutTx(ctx context.Context, tx Tx, rule VisibilityRule) error {
	err := Exec(ctx, tx, "put visibility rule", `
		INSERT INTO visibility_rules (thing, audience) VALUES ($1, $2)
		ON CONFLICT (thing) DO UPDATE SET audience = EXCLUDED.audience, updated_at = DEFAULT`,
		rule.Thing, rule.Audience)
	if err != nil {
		return err
	}
	err = Exec(ctx, tx, "clear visibility people", `DELETE FROM visibility_people WHERE thing_key = $1`, rule.Thing)
	if err != nil {
		return err
	}
	return visibilityPeopleTx(ctx, tx, rule)
}

// VisibilityAddTx writes a thing's first rule inside a transaction the caller
// owns, and never replaces one: ErrConflict when the thing already has a rule,
// so a repeated or mistaken call cannot change who sees what. ErrReferenced
// when a person named does not exist.
func VisibilityAddTx(ctx context.Context, tx Tx, rule VisibilityRule) error {
	err := Exec(ctx, tx, "add visibility rule", `
		INSERT INTO visibility_rules (thing, audience) VALUES ($1, $2)`,
		rule.Thing, rule.Audience)
	if err != nil {
		return err
	}
	return visibilityPeopleTx(ctx, tx, rule)
}

// visibilityPeopleTx writes the people a rule names, only for AudiencePeople.
func visibilityPeopleTx(ctx context.Context, tx Tx, rule VisibilityRule) error {
	if rule.Audience != AudiencePeople {
		return nil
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

// VisibilityDelete forgets the rule for a thing, so it is seen by whoever its
// module says by default. ErrNotFound when it had none.
func (db *DB) VisibilityDelete(ctx context.Context, thing string) error {
	return ExecOne(ctx, db, "delete visibility rule", `DELETE FROM visibility_rules WHERE thing = $1`, thing)
}
