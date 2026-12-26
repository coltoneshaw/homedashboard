// Command homedashboard is the web application: the JSON API and the embedded UI in
// one binary.
//
//	homedashboard              serve (the default)
//	homedashboard healthcheck  exit 0 when the local server answers /healthz
//	homedashboard version      print the build version
//	homedashboard push-key     make a key for notices on phones and print it, once
//
// and, on the host, straight against the database:
//
//	homedashboard seed [--reset] [--theme everyday]         fill an empty database with the sample family
//	homedashboard device add <name> [--kind wall|browser]   add a screen and print its enroll link
//	homedashboard parent add <name> [--pin 1234]            add a parent (asks for the PIN when not given)
//	homedashboard pin reset <name> [--pin 1234]             give someone a new PIN
//	homedashboard away off                                  turn away mode off, when no parent can
//
// healthcheck exists because the runtime image is distroless: there is no
// shell, curl or wget to probe with, so the binary probes itself. The host
// commands exist for the same reason, and because an empty database has no
// parent to sign in as: `parent add` and `device add` are how the first one
// and the first screen come to be.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// The household's timezone must load on the distroless image, which has
	// no zone database of its own.
	_ "time/tzdata"

	"github.com/coltoneshaw/homedashboard/internal/app"
	"github.com/coltoneshaw/homedashboard/internal/config"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	var err error
	switch {
	case cmd == "serve":
		err = serve(ctx)
	case cmd == "healthcheck":
		err = healthcheck(ctx)
	case cmd == "version":
		fmt.Println(version)
	case cmd == "push-key":
		err = pushKey(os.Stdout)
	case app.Handles(args):
		cli := app.CLI{Version: version, Log: newLogger("text"), In: os.Stdin, Out: os.Stdout}
		err = cli.Run(ctx, args)
	default:
		err = fmt.Errorf("unknown command %q; want serve, healthcheck, version, push-key, or one of:\n%s", cmd, app.Usage)
	}
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "homedashboard:", err)
		os.Exit(1)
	}
}

// pushKey prints a fresh INTEGRATION_WEBPUSH_VAPID_KEY. It is kept nowhere and
// goes to no log: whoever ran the command copies it into the environment.
func pushKey(out io.Writer) error {
	key, err := webpush.NewKey()
	if err != nil {
		return fmt.Errorf("push-key: %w", err)
	}
	if _, err := fmt.Fprintln(out, key); err != nil {
		return fmt.Errorf("push-key: %w", err)
	}
	return nil
}

func newLogger(format string) *slog.Logger {
	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, nil))
}

func serve(ctx context.Context) error {
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	return app.Serve(ctx, cfg, version, newLogger(cfg.LogFormat))
}

func healthcheck(ctx context.Context) error {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("healthcheck: LISTEN_ADDR: %w", err)
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// The target is this process's own listener, named by LISTEN_ADDR from its
	// own environment; there is no remote input to forge it from.
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody) //nolint:gosec // G704: own listener, see above
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // G704: own listener, see above
	if err != nil {
		return fmt.Errorf("healthcheck: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: status %d", resp.StatusCode)
	}
	return nil
}
