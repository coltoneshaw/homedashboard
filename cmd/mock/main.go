// Command mock serves a stand-in for an outside system, made-up data only,
// so the dashboard can be run and looked at without an account anywhere.
//
//	mock <ynab|google|immich|seerr|mealie|homeassistant|strava|speech|hear|all> [-addr 127.0.0.1:8501]
//
// Each stand-in is a package under internal/mock and one line in standIns.
// Their addresses do not overlap, so "all" serves them on one port, which is
// what a server with both MOCK_YNAB_URL and MOCK_GOOGLE_URL set needs.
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

	"github.com/coltoneshaw/homedashboard/internal/mock/google"
	"github.com/coltoneshaw/homedashboard/internal/mock/hear"
	"github.com/coltoneshaw/homedashboard/internal/mock/homeassistant"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/mock/mealie"
	"github.com/coltoneshaw/homedashboard/internal/mock/read"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/mock/speech"
	"github.com/coltoneshaw/homedashboard/internal/mock/strava"
	"github.com/coltoneshaw/homedashboard/internal/mock/ynab"
)

// standIns are the systems that can be stood in for, by name. Each is given
// the clock its data runs up to.
var standIns = map[string]func(now func() time.Time) http.Handler{
	"ynab":          ynab.New,
	"google":        google.New,
	"immich":        immich.New,
	"seerr":         seerr.New,
	"mealie":        mealie.New,
	"speech":        speech.New,
	"hear":          hear.New,
	"read":          read.New,
	"homeassistant": homeassistant.New,
	"strava":        strava.New,
	"all":           both,
}

// both serves every stand-in on one address, each on the paths its own system
// uses.
func both(now func() time.Time) http.Handler {
	y, g, i, m, me, ha, st, sp, he := ynab.New(now), google.New(now), immich.New(now), seerr.New(now), mealie.New(now), homeassistant.New(now), strava.New(now), speech.New(now), hear.New(now)
	rd := read.New(now)
	mux := http.NewServeMux()
	for _, path := range []string{"/oauth/", "/v1/"} {
		mux.Handle(path, y)
	}
	for _, path := range []string{"/o/", "/token", "/calendar/"} {
		mux.Handle(path, g)
	}
	mux.Handle("/api/", i)
	// Strava shares /oauth/ with YNAB: its sign-in and token calls are told
	// apart by the client id they carry. Its API is /api/v3/.
	mux.Handle("/oauth/authorize", byClient(st, y))
	mux.Handle("/oauth/token", byClient(st, y))
	mux.Handle("/api/v3/", st)
	for _, path := range []string{"/api/v1/", "/imageproxy/"} {
		mux.Handle(path, m)
	}
	// Mealie shares /api/ with Immich: its own paths are the longer ones.
	for _, path := range []string{"/api/recipes", "/api/recipes/", "/api/users/", "/api/media/"} {
		mux.Handle(path, me)
	}
	// So does Home Assistant, on exact paths.
	for _, path := range []string{"/api/config", "/api/states", "/api/template", "/api/services/", "/api/camera_proxy/"} {
		mux.Handle(path, ha)
	}
	// Piper's own two paths.
	mux.Handle("/synthesize", sp)
	mux.Handle("GET /health", sp)
	// whisper.cpp's path. Its /health is the same as Piper's, so Piper's answers.
	mux.Handle("/inference", he)
	// llama.cpp's path. It is longer than YNAB's /v1/, so it wins.
	mux.Handle("/v1/chat/completions", rd)
	return mux
}

// byClient sends a sign-in or a token call to the stand-in whose client id it
// carries, and everything else to the other.
func byClient(first, other http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ParseForm() == nil && r.Form.Get("client_id") == strava.ClientID {
			first.ServeHTTP(w, r)
			return
		}
		other.ServeHTTP(w, r)
	})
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
