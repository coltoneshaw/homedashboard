package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// digestEndpoint is the purpose of the digest an address is found by.
const digestEndpoint = "push:endpoint"

// whose binds a sealed value to its column and its device, so one copied to
// another row does not open.
func whose(column string, deviceID int64) string {
	return "push:" + column + ":" + strconv.FormatInt(deviceID, 10)
}

// sealedKeys is what is sealed in keys_sealed.
type sealedKeys struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

// seal makes the row for an address and keys that were already checked.
func (s *Service) seal(deviceID, personID int64, to *webpush.Endpoint, keys sealedKeys, vapidID string) (*store.PushSubscriptionParams, error) {
	hash, err := s.deps.Outside.Digest(digestEndpoint, to.URL())
	if err != nil {
		return nil, fmt.Errorf("push: digest address: %w", err)
	}
	endpoint, err := s.deps.Outside.Seal(whose("endpoint", deviceID), outside.NewSecret(to.URL()))
	if err != nil {
		return nil, fmt.Errorf("push: seal address: %w", err)
	}
	raw, err := json.Marshal(keys)
	if err != nil {
		return nil, fmt.Errorf("push: encode keys: %w", err)
	}
	sealed, err := s.deps.Outside.Seal(whose("keys", deviceID), outside.NewSecret(string(raw)))
	if err != nil {
		return nil, fmt.Errorf("push: seal keys: %w", err)
	}
	return &store.PushSubscriptionParams{
		DeviceID: deviceID, PersonID: personID, EndpointSealed: endpoint, KeysSealed: sealed,
		EndpointHash: hash, Service: string(to.Service()), VapidID: vapidID,
	}, nil
}

// opens reports whether a kept subscription can still be read with the seal
// key the server has.
func (s *Service) opens(row *store.PushSealed) bool {
	for column, sealed := range map[string]string{"endpoint": row.EndpointSealed, "keys": row.KeysSealed} {
		if _, err := s.deps.Outside.Open(whose(column, row.DeviceID), sealed); errors.Is(err, outside.ErrRevoked) {
			return false
		}
	}
	return true
}

// SealCheck opens every kept subscription's address and keys with the
// runtime's seal key and counts the rows that open. It only reads, and
// sends nothing.
func SealCheck(ctx context.Context, db *store.DB, rt *outside.Runtime) (kit.SealCount, error) {
	count := kit.SealCount{Table: "push_subscriptions"}
	if !rt.CanSeal() {
		return count, fmt.Errorf("push: seal check: no %s: %w", outside.SealKeyEnv, outside.ErrNotConfigured)
	}
	rows, err := db.PushSealedAll(ctx)
	if err != nil {
		return count, fmt.Errorf("push: seal check: %w", err)
	}
	for n := range rows {
		_, endpointErr := rt.Open(whose("endpoint", rows[n].DeviceID), rows[n].EndpointSealed)
		_, keysErr := rt.Open(whose("keys", rows[n].DeviceID), rows[n].KeysSealed)
		if endpointErr != nil || keysErr != nil {
			count.Failed++
			continue
		}
		count.Opened++
	}
	return count, nil
}
