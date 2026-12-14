// Command starter-migrate applies and rolls back the database schema.
//
//	starter-migrate up          apply every pending migration
//	starter-migrate down        roll back exactly one migration
//	starter-migrate down-to N   unwind to version N (0 empties the schema)
//	starter-migrate status      list migrations and whether each is applied
//
// A separate binary from the server so that "change the schema" is always a
// deliberate act with its own command line, never a side effect of a restart.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/coltoneshaw/starter/internal/config"
	"github.com/coltoneshaw/starter/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "starter-migrate:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: starter-migrate up | down | down-to N | status")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabaseURL, log)
	if err != nil {
		return err
	}
	defer db.Close()

	switch args[0] {
	case "up":
		n, err := db.Migrate(ctx, log)
		if err != nil {
			return err
		}
		log.Info("schema up to date", "applied", n)
		return nil
	case "down":
		return db.MigrateDown(ctx, log)
	case "down-to":
		if len(args) != 2 {
			return errors.New("usage: starter-migrate down-to N")
		}
		v, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil || v < 0 {
			return fmt.Errorf("down-to: %q is not a version", args[1])
		}
		return db.MigrateDownTo(ctx, log, v)
	case "status":
		status, err := db.MigrationStatus(ctx)
		if err != nil {
			return err
		}
		for _, m := range status {
			state := "pending"
			if m.Applied {
				state = "applied"
			}
			fmt.Printf("%05d  %-8s %s\n", m.Version, state, m.Name)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
