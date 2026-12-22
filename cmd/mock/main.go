// Command mock serves a stand-in for an outside system, made-up data only,
// so the dashboard can be run and looked at without an account anywhere.
//
//	mock ynab [-addr 127.0.0.1:8501]
//
// Each stand-in is a package under internal/mock and one line in standIns:
// a Google Calendar stand-in is added beside YNAB's the same way.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/mock/ynab"
)

// standIns are the systems that can be stood in for, by name. Each is given
// the clock its data runs up to.
var standIns = map[string]func(now func() time.Time) http.Handler{
	"ynab": ynab.New,
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "mock:", err)
		os.Exit(1)
	}
}

func run() error {
	names := make([]string, 0, len(standIns))
	for name := range standIns {
		names = append(names, name)
	}
	slices.Sort(names)
	if len(os.Args) < 2 || standIns[os.Args[1]] == nil {
		return fmt.Errorf("usage: mock <%s> [-addr host:port]", strings.Join(names, "|"))
	}
	name := os.Args[1]
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:8501", "where to listen")
	if err := flags.Parse(os.Args[2:]); err != nil {
		return fmt.Errorf("mock: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: *addr, Handler: standIns[name](time.Now), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	slog.Info("a stand-in is listening: made-up data only", "system", name, "addr", *addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("mock: %w", err)
	}
	return nil
}
