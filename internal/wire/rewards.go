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

// Reward is a reward as a parent sees it in Admin.
type Reward struct {
	ID int64 `json:"id"`
	RewardInput
	SortOrder int `json:"sortOrder"`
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
