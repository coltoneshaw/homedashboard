package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// SealCount is how many sealed rows of one table opened with the seal key
// and how many did not. It holds nothing about a value.
type SealCount struct {
	Table          string
	Opened, Failed int
}

// SealCheck opens every secret the kit keeps sealed, typed secrets and
// connected accounts, with the runtime's seal key, and counts what opens.
// It only reads, and an opened value goes no further than this function.
func SealCheck(ctx context.Context, db *store.DB, rt *outside.Runtime) ([]SealCount, error) {
	if !rt.CanSeal() {
		return nil, fmt.Errorf("kit: seal check: no %s: %w", outside.SealKeyEnv, outside.ErrNotConfigured)
	}
	secrets, err := db.IntegrationSecrets(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("kit: seal check: %w", err)
	}
	typed := SealCount{Table: "integration_secrets"}
	for n := range secrets {
		countOpen(&typed, rt, typedWhose(secrets[n].Key, secrets[n].Name), secrets[n].Sealed)
	}
	accounts, err := db.IntegrationAccounts(ctx, "")
	if err != nil {
		return nil, fmt.Errorf("kit: seal check: %w", err)
	}
	connected := SealCount{Table: "integration_accounts"}
	for n := range accounts {
		countOpen(&connected, rt, whose(accounts[n].Key, accounts[n].PersonID), accounts[n].Sealed)
	}
	return []SealCount{typed, connected}, nil
}

// countOpen adds one row to c: opened when it opens for its owner.
func countOpen(c *SealCount, rt *outside.Runtime, owner, sealed string) {
	if _, err := rt.Open(owner, sealed); err != nil {
		c.Failed++
		return
	}
	c.Opened++
}
