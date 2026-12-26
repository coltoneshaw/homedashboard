package rewards

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// seedRewards are the sample shop: five rewards, three of them on the wheel.
var seedRewards = []reward{
	{Title: "Pick the movie", Detail: "Friday family movie night", Cost: 10, IsOnWheel: true},
	{Title: "Ice cream trip", Detail: "Anywhere you like", Cost: 25, IsOnWheel: true},
	{Title: "Stay up 30 minutes late", Cost: 15, IsOnWheel: true},
	{Title: "Choose dinner", Detail: "Your pick, any night", Cost: 20},
	{Title: "A day out", Detail: "Park, pool or the zoo", Cost: 100},
}

// seedChoice is one thing a child chose last week. Refunded is a buy a parent
// gave back a few minutes later. They are written in this order, so the bank
// covers each one at the time it is paid.
type seedChoice struct {
	who      string
	kind     string
	title    string
	day      int
	hour     int
	min      int
	refunded bool
}

var seedChoices = []seedChoice{
	{who: "Wren", kind: "buy", title: "Choose dinner", day: -2, hour: 17, min: 45, refunded: true},
	{who: "Fi", kind: "buy", title: "Pick the movie", day: -5, hour: 18, min: 30},
	{who: "Wren", kind: "spin", title: "Ice cream trip", day: -3, hour: 19, min: 10},
}

// Seed writes the sample rewards for make seed, and what the children chose
// with the stars the chores seed earned.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	at := env.Clock.Now()
	byTitle := map[string]reward{}
	for _, r := range seedRewards {
		made, err := createReward(ctx, env.DB, r, at)
		if err != nil {
			return fmt.Errorf("rewards: seed: %w", err)
		}
		byTitle[r.Title] = made
	}
	rules, err := env.DB.StarsRules(ctx)
	if err != nil {
		return fmt.Errorf("rewards: seed: %w", err)
	}
	for _, c := range seedChoices {
		r := byTitle[c.title]
		cost := r.Cost
		if c.kind == "spin" {
			cost = rules.SpinCost
		}
		when := env.At(env.Day(c.day), c.hour, c.min)
		if err := seedChoose(ctx, env, &r, c, cost, when); err != nil {
			return fmt.Errorf("rewards: seed: %w", err)
		}
	}
	return nil
}

// seedChoose pays for one choice as redeem would, dated in the past, and
// gives it back five minutes later when it is refunded.
func seedChoose(ctx context.Context, env *seed.Env, r *reward, c seedChoice, cost int, when time.Time) error {
	who := env.P(c.who)
	return env.DB.InTx(ctx, func(tx store.Tx) error {
		id, err := nextRedemptionID(ctx, tx)
		if err != nil {
			return err
		}
		ledgerKind := "spend"
		if c.kind == "spin" {
			ledgerKind = "spin"
		}
		ref := strconv.FormatInt(id, 10)
		entry, err := env.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: ledgerKind, Amount: -cost, PersonID: &who, Source: "reward",
			SourceRef: ref, Note: r.Title, CreatedAt: when,
		})
		if err != nil {
			return err
		}
		if _, err := insertRedemption(ctx, tx, redemption{
			ID: id, Kind: c.kind, RewardID: r.ID, PersonID: &who, Cost: cost,
			StarEntryID: entry.ID, CreatedAt: when,
		}); err != nil {
			return err
		}
		env.Log(kit.SeedEntry("chores", when, who, choiceLine(who, c.kind, r.Title, cost)))
		if !c.refunded {
			return nil
		}
		back, err := env.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "refund", Amount: cost, PersonID: &who, Source: "reward",
			SourceRef: ref, Note: r.Title, ReversesID: &entry.ID, CreatedAt: when.Add(5 * time.Minute),
		})
		if err != nil {
			return err
		}
		return markRefunded(ctx, tx, id, back.ID)
	})
}
