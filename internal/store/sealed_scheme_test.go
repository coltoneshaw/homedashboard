package store_test

import (
	"fmt"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestEverySealedColumnIsChecked: `homedashboard seal check` opens every
// sealed column (kit.SealCheck and push.SealCheck). A new one is added there
// and here, or a restore could pass the check without opening it.
func TestEverySealedColumnIsChecked(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	got, err := db.RowsForTest(t.Context(), `
		SELECT table_name::text || '.' || column_name::text FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name LIKE '%sealed%' ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	checked := [][]string{
		{"integration_accounts.refresh_token_sealed"},
		{"integration_secrets.sealed_value"},
		{"push_subscriptions.endpoint_sealed"},
		{"push_subscriptions.keys_sealed"},
	}
	if fmt.Sprint(got) != fmt.Sprint(checked) {
		t.Fatalf("sealed columns %v, seal check opens %v", got, checked)
	}
}
