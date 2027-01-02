package wire

import "time"

// HouseLinkToken is the Home Assistant link token as Admin sees it: when it
// was made, by whom and when it was last used. Never the token.
type HouseLinkToken struct {
	CreatedAt time.Time `json:"createdAt"`
	// CreatedBy is the parent who made it, by name; absent when that person
	// is gone or the household's sign-in named nobody.
	CreatedBy  *string    `json:"createdBy,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// HouseLinkTokenState is the answer from GET /api/v1/house/link/token.
type HouseLinkTokenState struct {
	// Token is the live one, null when there is none.
	Token *HouseLinkToken `json:"token"`
}

// HouseLinkTokenMade is the answer from POST /api/v1/house/link/token.
type HouseLinkTokenMade struct {
	Token HouseLinkToken `json:"token"`
	// Secret is shown once; only its hash is stored.
	Secret string `json:"secret"`
}
