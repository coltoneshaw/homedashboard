package rewards

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	eventChosen   = "chores.reward_chosen"
	eventRefunded = "chores.refunded"

	notEnough      = "Not enough stars yet."
	nothingOnWheel = "Nothing is on the wheel yet."
	alreadyBack    = "Those stars were already given back."
	personGone     = "That person is not here any more."
	notYours       = "Only the person who chose this can give it back."
	laterSentence  = "Only a parent can give this back now."
	spinsStay      = "A spin cannot be taken back. Ask a parent."

	// undoWindow is how long whoever chose may take a choice back.
	undoWindow = 5 * time.Minute
)

// spendRoutes registers the shop and what the family does in it. Buying and
// spinning are open at the bare wall; giving a choice back is a parent's.
func (s *Service) spendRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-reward-shop", http.MethodGet, "/rewards", "The reward shop",
		"Rewards", auth.CapWall,
		kit.Describe("The bank's balance, what a spin costs, the active rewards in order and the last choice.")), s.shop)
	huma.Register(api, kit.Op("buy-reward", http.MethodPost, "/rewards/{id}/buy", "Buy a reward with stars",
		"Rewards", auth.CapWall,
		kit.Describe("Who chose is the signed-in person; at the bare wall the body may name a face or nobody. Answers 409 when the bank holds too few stars."),
		kit.Tells(eventChosen, ID, "stars")), s.buy)
	huma.Register(api, kit.Op("spin-wheel", http.MethodPost, "/rewards/spin", "Spin the wheel",
		"Rewards", auth.CapWall,
		kit.Describe("The server picks the reward, from those on the wheel; the caller cannot choose it. Answers 409 when the bank holds too few stars or nothing is on the wheel."),
		kit.Tells(eventChosen, ID, "stars")), s.spin)
	huma.Register(api, kit.Op("list-redemptions", http.MethodGet, "/rewards/redemptions", "What was chosen, newest first",
		"Rewards", auth.CapParent), s.redemptions)
	huma.Register(api, kit.Op("refund-redemption", http.MethodPost, "/rewards/redemptions/{id}/refund", "Give a choice back",
		"Rewards", auth.CapParent,
		kit.Describe("Puts the stars back in the bank. Answers 409 when it was already given back."),
		kit.Tells(eventRefunded, ID, "stars")), s.refund)
	huma.Register(api, kit.Op("undo-reward-choice", http.MethodDelete, "/rewards/redemptions/{id}", "Take back a choice",
		"Rewards", auth.CapWall,
		kit.Describe("Puts the stars back in the bank and answers the choice as given back. The person who chose may do it within 5 minutes, and so may the bare wall that made the buy; a parent any time. Buys only. Answers 409 with a sentence when it is a spin, someone else's, later than that or already given back."),
		kit.Tells(eventRefunded, ID, "stars")), s.undo)
}

// toWireRedemption is a redemption as this reader sees it: canUndo is what
// the undo route would do for them now, by the same rule.
func (s *Service) toWireRedemption(ctx context.Context, d *redemption) wire.Redemption {
	out := wire.Redemption{
		ID: d.ID, Kind: d.Kind, RewardID: d.RewardID, Title: d.Title, Cost: d.Cost,
		PersonID: d.PersonID, DoneByID: d.DoneByID, At: d.CreatedAt, IsRefunded: d.RefundEntryID != nil,
	}
	if out.IsRefunded || s.mayUndo(ctx, d) != nil {
		return out
	}
	out.CanUndo = true
	if !auth.From(ctx).Parent() {
		until := d.CreatedAt.Add(undoWindow)
		out.UndoUntil = &until
	}
	return out
}

type shopOutput struct{ Body wire.RewardShop }

func (s *Service) shop(ctx context.Context, _ *struct{}) (*shopOutput, error) {
	out, err := s.readShop(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: shop: %w", err))
	}
	return &shopOutput{Body: out}, nil
}

func (s *Service) readShop(ctx context.Context) (wire.RewardShop, error) {
	rows, err := listRewards(ctx, s.deps.DB)
	if err != nil {
		return wire.RewardShop{}, err
	}
	rules, err := s.deps.DB.StarsRules(ctx)
	if err != nil {
		return wire.RewardShop{}, err
	}
	balance, err := s.deps.DB.StarsBalance(ctx)
	if err != nil {
		return wire.RewardShop{}, err
	}
	gots, err := lastGot(ctx, s.deps.DB)
	if err != nil {
		return wire.RewardShop{}, err
	}
	latest, err := listRedemptions(ctx, s.deps.DB, 1)
	if err != nil {
		return wire.RewardShop{}, err
	}
	spin, err := lastSpin(ctx, s.deps.DB)
	if err != nil {
		return wire.RewardShop{}, err
	}
	byReward := make(map[int64]got, len(gots))
	for _, g := range gots {
		byReward[g.RewardID] = g
	}
	here := newHere(s.deps.DB)
	out := wire.RewardShop{
		Balance: balance, SpinCost: rules.SpinCost, StarsToSpin: starsToGo(rules.SpinCost, balance),
		Rewards: make([]wire.ShopReward, 0, len(rows)),
	}
	for i := range rows {
		r := toWire(&rows[i])
		if g, ok := byReward[r.ID]; ok {
			who, err := here.only(ctx, g.PersonID)
			if err != nil {
				return wire.RewardShop{}, err
			}
			r.LastGot = &wire.RewardGot{At: g.At, PersonID: who}
		}
		out.Rewards = append(out.Rewards, wire.ShopReward{Reward: r, StarsToGo: starsToGo(r.Cost, balance)})
	}
	if spin != nil {
		who, err := here.only(ctx, spin.PersonID)
		if err != nil {
			return wire.RewardShop{}, err
		}
		out.SpinLastGot = &wire.RewardGot{At: spin.At, PersonID: who}
	}
	if len(latest) > 0 {
		last := s.toWireRedemption(ctx, &latest[0])
		if last.PersonID, err = here.only(ctx, last.PersonID); err != nil {
			return wire.RewardShop{}, err
		}
		if last.DoneByID, err = here.only(ctx, last.DoneByID); err != nil {
			return wire.RewardShop{}, err
		}
		out.LastRedemption = &last
	}
	return out, nil
}

// here answers whether a person is still in the family, reading each one
// once. A family read never names someone who has been switched off.
type here struct {
	db   kit.PeopleReader
	seen map[int64]bool
}

func newHere(db kit.PeopleReader) *here { return &here{db: db, seen: map[int64]bool{}} }

// only answers id when that person is active, nil otherwise.
func (h *here) only(ctx context.Context, id *int64) (*int64, error) {
	if id == nil {
		return nil, nil
	}
	active, ok := h.seen[*id]
	if !ok {
		_, err := kit.ActivePerson(ctx, h.db, *id)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("rewards: read person: %w", err)
		}
		active = err == nil
		h.seen[*id] = active
	}
	if !active {
		return nil, nil
	}
	return id, nil
}

// starsToGo is how many more stars cost needs, never below zero.
func starsToGo(cost, balance int) int { return max(0, cost-balance) }

// chooser says who a choice is for, and who made it for them. A signed-in
// kid chooses as themselves and may name only themselves (anyone else is
// 403, by kit.ActFor). A signed-in parent who names someone chooses for
// that person: they are who it is for, and the parent is who did it; naming
// nobody, or themselves, is the parent's own. At the bare wall the caller
// may name a face from the family, or nobody. Spending never needs a face.
// A service token has no hand at the wall. Stars are one family bank, so
// who it is for changes whose name is on the choice, never what is taken.
func (s *Service) chooser(ctx context.Context, named *int64) (who, doneBy *int64, err error) {
	p := auth.From(ctx)
	if p.Kind == auth.KindService {
		return nil, nil, home.ErrForbidden
	}
	signedIn := p.Kind == auth.KindPIN || p.Kind == auth.KindSSO
	if signedIn && p.Role == auth.RoleKid && named != nil {
		if err := kit.ActFor(ctx, *named); err != nil {
			return nil, nil, err
		}
	}
	if id, ok := kit.Actor(ctx); ok && (named == nil || p.Role != auth.RoleParent || *named == id) {
		return &id, nil, nil
	}
	if named == nil {
		return nil, nil, nil
	}
	person, err := kit.ActivePerson(ctx, s.deps.DB, *named)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil, kit.Invalid(personGone)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("rewards: who chose: %w", err)
	}
	if parent, ok := kit.Actor(ctx); ok {
		return &person.ID, &parent, nil
	}
	return &person.ID, nil, nil
}

// A body is optional: leaving it out is Skip.
type choiceInput struct {
	Body *wire.RewardChoice
}

type buyInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body *wire.RewardChoice
}

type redemptionOutput struct{ Body wire.RedemptionResult }

// redeem pays for a choice inside the caller's transaction: the stars leave
// the bank through the star bank, whose row lock makes two spends at once
// take turns and whose CHECK refuses the one the bank cannot cover, then
// the redemption is written. ErrInsufficientStars when the bank is short.
func (s *Service) redeem(ctx context.Context, tx store.Tx, kind string, r *reward, cost int, who, doneBy *int64) (redemption, error) {
	id, err := nextRedemptionID(ctx, tx)
	if err != nil {
		return redemption{}, err
	}
	ledgerKind := "spend"
	if kind == "spin" {
		ledgerKind = "spin"
	}
	entry, err := s.deps.DB.StarsApplyTx(ctx, tx, store.StarEntry{
		Kind: ledgerKind, Amount: -cost, PersonID: who, Source: "reward",
		SourceRef: strconv.FormatInt(id, 10), Note: r.Title,
	})
	if err != nil {
		return redemption{}, err
	}
	d := redemption{
		ID: id, Kind: kind, RewardID: r.ID, PersonID: who, Cost: cost,
		StarEntryID: entry.ID, CreatedAt: s.deps.Clock.Now(), DoneByID: doneBy,
	}
	// A buy made with nobody signed in remembers its screen, so only that
	// screen may take it back.
	if p := auth.From(ctx); kind == "buy" && p.Kind == auth.KindDevice && p.DeviceID != 0 {
		d.BareDeviceID = &p.DeviceID
	}
	made, err := insertRedemption(ctx, tx, d)
	if err == nil && who != nil {
		kit.Logs(ctx, choiceLine(*who, kind, r.Title, cost))
	}
	return made, err
}

func (s *Service) answer(ctx context.Context, d *redemption) (*redemptionOutput, error) {
	balance, err := s.deps.DB.StarsBalance(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: balance: %w", err))
	}
	return &redemptionOutput{Body: wire.RedemptionResult{Redemption: s.toWireRedemption(ctx, d), StarBalance: balance}}, nil
}

func (s *Service) buy(ctx context.Context, in *buyInput) (*redemptionOutput, error) {
	who, doneBy, err := s.chooser(ctx, named(in.Body))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var made redemption
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		r, err := getReward(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		made, err = s.redeem(ctx, tx, "buy", &r, r.Cost, who, doneBy)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrInsufficientStars, notEnough))
	}
	return s.answer(ctx, &made)
}

func (s *Service) spin(ctx context.Context, in *choiceInput) (*redemptionOutput, error) {
	who, doneBy, err := s.chooser(ctx, named(in.Body))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rules, err := s.deps.DB.StarsRules(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: spin cost: %w", err))
	}
	var made redemption
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		wheel, err := listWheel(ctx, tx)
		if err != nil {
			return err
		}
		if len(wheel) == 0 {
			return kit.Refuse(nothingOnWheel)
		}
		i := s.pick(len(wheel))
		if i < 0 || i >= len(wheel) {
			return fmt.Errorf("rewards: the wheel picked %d of %d", i, len(wheel))
		}
		made, err = s.redeem(ctx, tx, "spin", &wheel[i], rules.SpinCost, who, doneBy)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrInsufficientStars, notEnough))
	}
	return s.answer(ctx, &made)
}

type redemptionsInput struct {
	Limit int `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"How many, newest first."`
}

type redemptionsOutput struct{ Body wire.Redemptions }

func (s *Service) redemptions(ctx context.Context, in *redemptionsInput) (*redemptionsOutput, error) {
	rows, err := listRedemptions(ctx, s.deps.DB, in.Limit)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("rewards: redemptions: %w", err))
	}
	out := wire.Redemptions{Redemptions: make([]wire.Redemption, 0, len(rows))}
	for i := range rows {
		out.Redemptions = append(out.Redemptions, s.toWireRedemption(ctx, &rows[i]))
	}
	return &redemptionsOutput{Body: out}, nil
}

type refundOutput struct{ Body wire.Redemption }

func (s *Service) refund(ctx context.Context, in *kit.IDPath) (*refundOutput, error) {
	return s.giveBack(ctx, in.ID, nil)
}

// undo is the refund for whoever just chose. A parent may any time (a buy).
// Within five minutes by the server's clock: the person who chose, signed
// in, and the screen a buy was made on with nobody signed in. A spin stays:
// a prize won must not become a free re-roll.
func (s *Service) undo(ctx context.Context, in *kit.IDPath) (*refundOutput, error) {
	return s.giveBack(ctx, in.ID, func(d *redemption) error { return s.mayUndo(ctx, d) })
}

// mayUndo is the one rule for taking a choice back, for the route and for
// canUndo on the wire. Nil when this caller may, else the refusal.
func (s *Service) mayUndo(ctx context.Context, d *redemption) error {
	if d.Kind != "buy" {
		return kit.Refuse(spinsStay)
	}
	who := auth.From(ctx)
	if who.Parent() {
		return nil
	}
	if who.Kind == auth.KindService {
		return home.ErrForbidden
	}
	actor, signedIn := kit.Actor(ctx)
	mine := signedIn && d.PersonID != nil && actor == *d.PersonID
	sameWall := !signedIn && who.Kind == auth.KindDevice && d.BareDeviceID != nil && who.DeviceID == *d.BareDeviceID
	if !mine && !sameWall {
		return kit.Refuse(notYours)
	}
	if d.RefundEntryID != nil {
		return kit.Refuse(alreadyBack)
	}
	if s.deps.Clock.Now().Sub(d.CreatedAt) > undoWindow {
		return kit.Refuse(laterSentence)
	}
	return nil
}

// giveBack puts a redemption's stars back as a refund line in the ledger, in
// one transaction that locks the row, so two at once return them once. allow,
// when given, may say no after the row is read.
func (s *Service) giveBack(ctx context.Context, id int64, allow func(*redemption) error) (*refundOutput, error) {
	var made redemption
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		d, err := lockRedemption(ctx, tx, id)
		if err != nil {
			return err
		}
		if allow != nil {
			if err := allow(&d); err != nil {
				return err
			}
		}
		if d.RefundEntryID != nil {
			return kit.Refuse(alreadyBack)
		}
		entry, err := s.deps.DB.StarsApplyTx(ctx, tx, store.StarEntry{
			Kind: "refund", Amount: d.Cost, PersonID: d.PersonID, Source: "reward",
			SourceRef: strconv.FormatInt(d.ID, 10), Note: d.Title, ReversesID: &d.StarEntryID,
		})
		if err != nil {
			return err
		}
		if err := markRefunded(ctx, tx, d.ID, entry.ID); err != nil {
			return err
		}
		made, err = getRedemption(ctx, tx, d.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// The stars are back, so a line that cannot be written is logged and the
	// refund still answers.
	var who int64
	if made.PersonID != nil {
		who = *made.PersonID
		kit.Logs(ctx, kit.LogLine{
			PersonID: who, Kind: "refunded", Title: fmt.Sprintf("Given back: %s (%+d %s)", made.Title, made.Cost, starWord(made.Cost)),
		})
	}
	if err := kit.Record(context.WithoutCancel(ctx), s.deps, kit.Entry{
		Module: ID, Kind: "refund", Title: "Gave a reward back", Detail: made.Title, PersonID: who,
		Facts: []kit.Fact{kit.Count("stars", made.Cost)},
	}); err != nil {
		kit.Log(ctx, s.deps.Log).Error("rewards: could not record a refund", "error", err)
	}
	out := s.toWireRedemption(ctx, &made)
	return &refundOutput{Body: out}, nil
}

// named is the face a caller picked, nil when the body was left out or names
// nobody.
func named(c *wire.RewardChoice) *int64 {
	if c == nil {
		return nil
	}
	return c.PersonID
}

// choiceLine is what a buy or a spin says in the chooser's log. The family
// sees who got what (GET /rewards names the last buyer to every reader), so
// the entry has no Thing and is not private: whoever reads the shop reads it.
func choiceLine(personID int64, kind, title string, cost int) kit.LogLine {
	text := fmt.Sprintf("Got: %s (%+d %s)", title, -cost, starWord(cost))
	if kind == "spin" {
		text = fmt.Sprintf("Spun the wheel and won %s (%+d %s)", title, -cost, starWord(cost))
	}
	return kit.LogLine{PersonID: personID, Kind: kind, Title: text}
}

// starWord is star or stars for a count.
func starWord(n int) string {
	if n == 1 || n == -1 {
		return "star"
	}
	return "stars"
}
