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

// HouseLinkStatus is the answer from GET /api/v1/house/link/status, a parent
// only: the token and the link as this copy of the wall sees them. Every field
// is always sent, null when it does not apply.
type HouseLinkStatus struct {
	HasToken bool `json:"hasToken"`
	// Token is the live token, null when there is none.
	Token  *HouseLinkToken `json:"token"`
	Linked bool            `json:"linked"`
	// ConnectedSince is when the open link began, null when not linked.
	ConnectedSince *time.Time `json:"connectedSince"`
	// DownSince is when the last link ended, null when linked or never linked.
	DownSince *time.Time `json:"downSince"`
	// Address is the open link's caller address as the wall sees it, never
	// stored; null when not linked.
	Address *string `json:"address"`
	// IntegrationVersion and HomeAssistantVersion are from the open link's
	// hello, null when not linked.
	IntegrationVersion   *string `json:"integrationVersion"`
	HomeAssistantVersion *string `json:"homeAssistantVersion"`
	// Things is how many things the open link sent, 0 when not linked.
	Things int `json:"things"`
	// Refusal is the last refusal, null when there has been none.
	Refusal *HouseLinkRefusal `json:"refusal"`
}

// HouseLinkRefusal is why the wall last refused or closed the link.
type HouseLinkRefusal struct {
	Code     string    `json:"code" enum:"already_linked,version,too_big,too_fast,not_protocol,revoked" tstype:"'already_linked' | 'version' | 'too_big' | 'too_fast' | 'not_protocol' | 'revoked'"`
	Sentence string    `json:"sentence"`
	At       time.Time `json:"at"`
}
