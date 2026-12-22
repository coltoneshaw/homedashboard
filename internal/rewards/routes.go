package rewards

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	// ID is the topic the rewards' screens read again. The module is
	// Chores, so its events are chores.*.
	ID = "chores"

	eventChanged       = "chores.changed"
	eventRulesChanged  = "stars.rules_changed"
	eventStarsAdjusted = "stars.adjusted"
)

// Routes are the parents' endpoints for rewards, star rules and the ledger.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-rewards", http.MethodGet, "/rewards", "The rewards, in order",
		"Rewards", auth.CapParent), s.list)
	huma.Register(api, kit.Op("add-reward", http.MethodPost, "/rewards", "Add a reward",
		"Rewards", auth.CapParent, kit.Status(http.StatusCreated), kit.Tells(eventChanged, ID)), s.add)
	// Registered before the {id} routes so the path is never read as an id.
	huma.Register(api, kit.Op("order-rewards", http.MethodPut, "/rewards/order", "Put the rewards in order",
		"Rewards", auth.CapParent, kit.Describe("Every active reward's id once, else 422."), kit.Tells(eventChanged, ID)), s.order)
	huma.Register(api, kit.Op("change-reward", http.MethodPut, "/rewards/{id}", "Change a reward",
		"Rewards", auth.CapParent, kit.Tells(eventChanged, ID)), s.change)
	huma.Register(api, kit.Op("remove-reward", http.MethodDelete, "/rewards/{id}", "Remove a reward",
		"Rewards", auth.CapParent, kit.Status(http.StatusNoContent),
		kit.Describe("Archives the reward: what was already chosen keeps pointing at it."), kit.Tells(eventChanged, ID)), s.remove)

	huma.Register(api, kit.Op("get-star-rules", http.MethodGet, "/stars/rules", "The star rules",
		"Stars", auth.CapParent), s.getRules)
	huma.Register(api, kit.Op("change-star-rules", http.MethodPut, "/stars/rules", "Change the star rules",
		"Stars", auth.CapParent,
		kit.Describe("The stars a new weekly or monthly job starts with, and what a spin costs. A job's own stars are set on the job."),
		kit.Tells(eventRulesChanged, "stars", ID)), s.changeRules)
	huma.Register(api, kit.Op("adjust-stars", http.MethodPost, "/stars/adjust", "Add or take out stars by hand",
		"Stars", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("Answers 409 when taking out more than the bank holds."), kit.Tells(eventStarsAdjusted, "stars")), s.adjust)
	huma.Register(api, kit.Op("list-star-ledger", http.MethodGet, "/stars/ledger", "The star ledger, newest first",
		"Stars", auth.CapParent), s.ledger)
}

func toWire(r *reward) wire.Reward {
	return wire.Reward{
		ID: r.ID, SortOrder: r.SortOrder,
		RewardInput: wire.RewardInput{Title: r.Title, Detail: r.Detail, Cost: r.Cost, IsOnWheel: r.IsOnWheel},
	}
}

func fromWire(in wire.RewardInput) reward {
	return reward{Title: in.Title, Detail: in.Detail, Cost: in.Cost, IsOnWheel: in.IsOnWheel}
}

type listOutput struct{ Body wire.Rewards }

type oneOutput struct{ Body wire.Reward }

func (s *Service) wireList(ctx context.Context) (wire.Rewards, error) {
	rows, err := listRewards(ctx, s.deps.DB)
	if err != nil {
		return wire.Rewards{}, fmt.Errorf("rewards: %w", err)
	}
	out := wire.Rewards{Rewards: make([]wire.Reward, 0, len(rows))}
	for i := range rows {
		out.Rewards = append(out.Rewards, toWire(&rows[i]))
	}
	return out, nil
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	out, err := s.wireList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &listOutput{Body: out}, nil
}

type addInput struct{ Body wire.RewardInput }

func (s *Service) add(ctx context.Context, in *addInput) (*oneOutput, error) {
	made, err := createReward(ctx, s.deps.DB, fromWire(in.Body), s.deps.Clock.Now())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &oneOutput{Body: toWire(&made)}, nil
}

type changeInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.RewardInput
}

func (s *Service) change(ctx context.Context, in *changeInput) (*oneOutput, error) {
	made, err := updateReward(ctx, s.deps.DB, in.ID, fromWire(in.Body), s.deps.Clock.Now())
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &oneOutput{Body: toWire(&made)}, nil
}

func (s *Service) remove(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := archiveReward(ctx, s.deps.DB, in.ID, s.deps.Clock.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

type orderInput struct{ Body wire.RewardOrder }

func (s *Service) order(ctx context.Context, in *orderInput) (*listOutput, error) {
	at := s.deps.Clock.Now()
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		rows, err := listRewards(ctx, tx)
		if err != nil {
			return err
		}
		want := slices.Clone(in.Body.IDs)
		have := make([]int64, 0, len(rows))
		for i := range rows {
			have = append(have, rows[i].ID)
		}
		slices.Sort(want)
		slices.Sort(have)
		if !slices.Equal(want, have) {
			return kit.Invalid("Give every reward once.")
		}
		for i, id := range in.Body.IDs {
			if err := setRewardOrder(ctx, tx, id, i+1, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out, err := s.wireList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &listOutput{Body: out}, nil
}

type rulesOutput struct{ Body wire.StarRules }

func toWireRules(r store.StarRules) wire.StarRules {
	return wire.StarRules{StarsPerWeeklyJob: r.StarsPerWeeklyJob, StarsPerMonthlyJob: r.StarsPerMonthlyJob, SpinCost: r.SpinCost}
}

func (s *Service) getRules(ctx context.Context, _ *struct{}) (*rulesOutput, error) {
	r, err := s.deps.DB.StarsRules(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: %w", err))
	}
	return &rulesOutput{Body: toWireRules(r)}, nil
}

type changeRulesInput struct{ Body wire.StarRules }

func (s *Service) changeRules(ctx context.Context, in *changeRulesInput) (*rulesOutput, error) {
	r, err := s.deps.DB.StarsRulesUpdate(ctx, store.StarRules{
		StarsPerWeeklyJob: in.Body.StarsPerWeeklyJob, StarsPerMonthlyJob: in.Body.StarsPerMonthlyJob, SpinCost: in.Body.SpinCost,
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: %w", err))
	}
	return &rulesOutput{Body: toWireRules(r)}, nil
}

type adjustInput struct{ Body wire.StarAdjust }

type entryOutput struct{ Body wire.StarEntry }

func toWireEntry(e store.StarEntry) wire.StarEntry {
	return wire.StarEntry{
		ID: e.ID, Kind: e.Kind, Amount: e.Amount, PersonID: e.PersonID, Source: e.Source,
		Note: e.Note, ReversesID: e.ReversesID, At: e.CreatedAt,
	}
}

func (s *Service) adjust(ctx context.Context, in *adjustInput) (*entryOutput, error) {
	if in.Body.Amount == 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Say how many stars to add or take out."))
	}
	var made store.StarEntry
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		made, err = s.deps.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "adjust", Amount: in.Body.Amount, Source: "admin", Note: in.Body.Note,
		})
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrInsufficientStars, "The bank does not hold that many stars."))
	}
	// The stars have moved, so a line that cannot be written is logged and
	// the change still answers. The caller may have gone; the line is owed.
	if err := kit.Record(context.WithoutCancel(ctx), s.deps, kit.Entry{
		Module: ID, Kind: "adjust", Title: "Adjusted the star bank", Detail: in.Body.Note,
		Facts: []kit.Fact{kit.Count("stars", in.Body.Amount)},
	}); err != nil {
		kit.Log(ctx, s.deps.Log).Error("rewards: could not record a star adjust", "error", err)
	}
	return &entryOutput{Body: toWireEntry(made)}, nil
}

type ledgerInput struct {
	Limit int `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"How many entries, newest first."`
}

type ledgerOutput struct{ Body wire.StarLedger }

func (s *Service) ledger(ctx context.Context, in *ledgerInput) (*ledgerOutput, error) {
	rows, err := s.deps.DB.StarsLedgerList(ctx, in.Limit)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: %w", err))
	}
	out := wire.StarLedger{Entries: make([]wire.StarEntry, 0, len(rows))}
	for _, e := range rows {
		out.Entries = append(out.Entries, toWireEntry(e))
	}
	return &ledgerOutput{Body: out}, nil
}
