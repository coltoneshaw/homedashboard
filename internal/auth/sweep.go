package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// SweepJobName is the sweep's name in logs.
const SweepJobName = "auth.sweep"

// SweepEvery is how often the sweep runs.
const SweepEvery = 10 * time.Minute

// SweepJob clears what claims and enroll links leave behind: claims that
// lapsed more than an hour ago, enroll codes used or lapsed more than a day
// ago, wrong-code counts that ran out, and wrong PINs older than the long
// window. A device claimed but never finished
// stays, like an unopened link: Admin shows it "Never seen" with Remove.
func SweepJob(db *store.DB) worker.Job {
	return worker.Job{
		Name:  SweepJobName,
		Every: SweepEvery,
		Run: func(ctx context.Context) error {
			if _, err := db.ClaimsSweep(ctx); err != nil {
				return fmt.Errorf("auth: sweep: %w", err)
			}
			if _, err := db.PinMissesSweep(ctx, db.Now().Add(-PinDayWindow)); err != nil {
				return fmt.Errorf("auth: sweep: %w", err)
			}
			return nil
		},
	}
}
