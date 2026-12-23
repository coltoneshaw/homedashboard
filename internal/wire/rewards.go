package wire

import "time"

// RewardInput is the request body for adding or changing a reward. The
// bounds mirror the CHECKs on rewards.
type RewardInput struct {
	Title  string `json:"title" minLength:"1" maxLength:"40"`
	Detail string `json:"detail,omitempty" maxLength:"80"`
	// Cost is the price in stars.
	Cost int `json:"cost" minimum:"1" maximum:"500"`
	// IsOnWheel puts the reward among those the spin can give.
	IsOnWheel bool `json:"isOnWheel"`
}

// Reward is a reward in the shop and in Admin.
type Reward struct {
	ID          int64 `json:"id"`
	RewardInput `tstype:",extends"`
	SortOrder   int `json:"sortOrder"`
	// LastGot is when it was last chosen and not given back, absent when it
	// never was. Only the shop fills it in.
	LastGot *RewardGot `json:"lastGot,omitempty"`
}

// ShopReward is a reward as the shop shows it, with how far the bank is from
// it. Only the shop sends it: Admin's list has no bank in reach.
type ShopReward struct {
	Reward `tstype:",extends"`
	// StarsToGo is how many more stars the bank needs for it, zero when the
	// bank covers it.
	StarsToGo int `json:"starsToGo"`
}

// RewardGot is the last time a reward was chosen.
type RewardGot struct {
	At time.Time `json:"at"`
	// PersonID is who chose it, absent when nobody was named.
	PersonID *int64 `json:"personId,omitempty"`
}

// RewardShop is the answer to opening the shop: what the family can spend,
// what is on offer and what a spin costs.
type RewardShop struct {
	Balance  int `json:"balance"`
	SpinCost int `json:"spinCost"`
	// StarsToSpin is how many more stars a spin needs, zero when the bank
	// covers it.
	StarsToSpin int          `json:"starsToSpin"`
	Rewards     []ShopReward `json:"rewards"`
	// LastRedemption is the newest choice, given back or not.
	LastRedemption *Redemption `json:"lastRedemption,omitempty"`
	// SpinLastGot is when the wheel was last spun and who chose, absent when
	// it never was. A spin given back does not count.
	SpinLastGot *RewardGot `json:"spinLastGot,omitempty"`
}

// RewardChoice is the request body for buying a reward or spinning the
// wheel. A kid signed in chooses as themselves and may name only themselves.
// A parent signed in who names someone chooses for them, and the parent is
// written down as who did it; with nobody named a parent chooses as
// themselves. At the bare wall it names a face, or nobody.
type RewardChoice struct {
	PersonID *int64 `json:"personId,omitempty" minimum:"1" doc:"Who it is for, from the faces. Leave out to skip, or to choose as yourself when signed in."`
}

// Redemption is one reward chosen with stars, by buying it or by the spin.
type Redemption struct {
	ID       int64  `json:"id"`
	Kind     string `json:"kind" enum:"buy,spin" tstype:"'buy' | 'spin'"`
	RewardID int64  `json:"rewardId"`
	// Title is the reward's, as it is now.
	Title string `json:"title"`
	// Cost is what was paid then.
	Cost int `json:"cost"`
	// PersonID is who it is for.
	PersonID *int64 `json:"personId,omitempty"`
	// DoneByID is the parent who chose it for them at their page. Absent
	// when the person chose for themselves.
	DoneByID   *int64    `json:"doneById,omitempty"`
	At         time.Time `json:"at"`
	IsRefunded bool      `json:"isRefunded"`
	// CanUndo is whether this reader, on this screen, could take it back
	// now. The server is still the judge when they try.
	CanUndo bool `json:"canUndo"`
	// UndoUntil is when CanUndo ends. Null when it is false or not
	// time-limited (a parent).
	UndoUntil *time.Time `json:"undoUntil" nullable:"true" tstype:"string | null"`
}

// RedemptionResult is the answer to buying or spinning: what was chosen
// and what is left in the bank.
type RedemptionResult struct {
	Redemption  Redemption `json:"redemption"`
	StarBalance int        `json:"starBalance"`
}

// Redemptions is the answer to listing what was chosen, newest first.
type Redemptions struct {
	Redemptions []Redemption `json:"redemptions"`
}

// Rewards is the answer to listing rewards: the active ones, in order.
type Rewards struct {
	Rewards []Reward `json:"rewards"`
}

// RewardOrder is the request body for ordering rewards: every active
// reward's id once, in the order wanted.
type RewardOrder struct {
	IDs []int64 `json:"ids" maxItems:"500" minimum:"1"`
}

// StarRules is what a new job starts with and what a spin costs. A job's own
// stars are set on the job.
type StarRules struct {
	StarsPerWeeklyJob  int `json:"starsPerWeeklyJob" minimum:"1" maximum:"10"`
	StarsPerMonthlyJob int `json:"starsPerMonthlyJob" minimum:"1" maximum:"20"`
	SpinCost           int `json:"spinCost" minimum:"5" maximum:"200" multipleOf:"5"`
}

// StarAdjust is the request body for putting stars in the bank or taking
// them out by hand.
type StarAdjust struct {
	// Amount is what to add, or take out when negative.
	Amount int    `json:"amount" minimum:"-500" maximum:"500"`
	Note   string `json:"note" minLength:"1" maxLength:"200"`
}

// StarEntry is one line of the star ledger.
type StarEntry struct {
	ID     int64  `json:"id"`
	Kind   string `json:"kind" enum:"earn,undo,spend,spin,refund,adjust" tstype:"'earn' | 'undo' | 'spend' | 'spin' | 'refund' | 'adjust'"`
	Amount int    `json:"amount"`
	// PersonID is who it was for, absent for the family as a whole.
	PersonID   *int64    `json:"personId,omitempty"`
	Source     string    `json:"source"`
	Note       string    `json:"note"`
	ReversesID *int64    `json:"reversesId,omitempty"`
	At         time.Time `json:"at"`
}

// StarLedger is the answer to listing the ledger: newest first.
type StarLedger struct {
	Entries []StarEntry `json:"entries"`
}
