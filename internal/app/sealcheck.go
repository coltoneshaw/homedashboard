package app

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/push"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// sealCheckFromEnv connects to the database the environment names and runs
// the seal check. It assembles no app: no module, job, bus or server starts,
// and nothing outside the database is called.
func (c CLI) sealCheckFromEnv(ctx context.Context, flags map[string]string) error {
	if err := onlyFlags(flags); err != nil {
		return err
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	if cfg.SealKey == "" {
		return said("seal check: " + outside.SealKeyEnv + " is not set")
	}
	db, err := store.Open(ctx, cfg.DatabaseURL, c.Log, clock.System())
	if err != nil {
		return err
	}
	defer db.Close()
	return c.sealCheck(ctx, db, cfg.SealKey)
}

// sealCheck opens every sealed row in db with sealKey and prints how many
// opened and how many did not, per table: proof that a restored copy opens
// with the seal key kept beside it. It only reads, and prints no value, no
// length and never the key. Any row that does not open is an error.
func (c CLI) sealCheck(ctx context.Context, db *store.DB, sealKey string) error {
	if sealKey == "" {
		return said("seal check: " + outside.SealKeyEnv + " is not set")
	}
	rt, err := outside.NewRuntime(c.Version, sealKey)
	if err != nil {
		return err
	}
	ctx = store.ReadOnly(ctx)
	counts, err := kit.SealCheck(ctx, db, rt)
	if err != nil {
		return err
	}
	phones, err := push.SealCheck(ctx, db, rt)
	if err != nil {
		return err
	}
	counts = append(counts, phones)
	failed := 0
	for _, n := range counts {
		if err := c.print(fmt.Sprintf("%s: %d opened, %d failed\n", n.Table, n.Opened, n.Failed)); err != nil {
			return err
		}
		failed += n.Failed
	}
	if failed > 0 {
		return said(fmt.Sprintf("seal check: %d sealed rows did not open with %s", failed, outside.SealKeyEnv))
	}
	return nil
}
