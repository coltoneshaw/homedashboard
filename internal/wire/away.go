package wire

import "time"

// Away is the answer from GET and PUT /api/v1/away: whether the household is
// away.
type Away struct {
	Away bool `json:"away"`
	// Since is when it was turned on. Left out while home, and for a wall.
	Since *time.Time `json:"since,omitempty"`
	// By is who turned it on, for a parent. Left out while home, for a wall,
	// for anyone else, and when the household sign-in named nobody.
	By *AwayBy `json:"by,omitempty"`
}

// AwayBy is the parent who turned away mode on.
type AwayBy struct {
	PersonID int64  `json:"personId"`
	Name     string `json:"name"`
}

// AwaySet is the request body for PUT /api/v1/away.
type AwaySet struct {
	Away bool `json:"away"`
}
