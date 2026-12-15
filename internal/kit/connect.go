package kit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What an outside system is, as Admin shows it.
const (
	// IntegrationPlanned is one the plan names and no module has built.
	IntegrationPlanned = "planned"
	// IntegrationNeedsSetup is missing a secret or a required field.
	IntegrationNeedsSetup = "needs_setup"
	// IntegrationReady has everything it needs and has not been tried.
	IntegrationReady = "ready"
	// IntegrationConnected answered the last time it was tried.
	IntegrationConnected = "connected"
	// IntegrationFailing did not.
	IntegrationFailing = "failing"
)

const (
	// integrationsTopic is what an open Admin refetches when one changes.
	integrationsTopic = "integrations"
	// integrationNotice is raised while an integration is failing, with the
	// integration's key as its subject.
	integrationNotice = "admin.integration"
)

// IntegrationOf returns the outside system a module declared under a key.
func IntegrationOf(d home.Deps, key string) (home.Integration, bool) {
	if d.Src == nil {
		return home.Integration{}, false
	}
	for i := range d.Src.Integrations {
		if d.Src.Integrations[i].Key == key {
			return d.Src.Integrations[i], true
		}
	}
	return home.Integration{}, false
}

// IntegrationSettings is what a parent set for an integration's fields over
// their defaults, and nothing it did not declare.
func IntegrationSettings(i *home.Integration, kept map[string]string) map[string]string {
	out := make(map[string]string, len(i.Fields))
	for _, field := range i.Fields {
		out[field.Key] = field.Default
		if value := strings.TrimSpace(kept[field.Key]); value != "" {
			out[field.Key] = value
		}
	}
	return out
}

// IntegrationMissing is what an integration still needs before it can be
// tried: the environment variables that were not given, then the labels of
// the required fields a parent has not filled in.
func IntegrationMissing(d home.Deps, i *home.Integration, settings map[string]string) (env, fields []string) {
	env = d.Secrets.Missing(i.Key, i.Secrets)
	for _, field := range i.Fields {
		if field.Required && settings[field.Key] == "" {
			fields = append(fields, field.Label)
		}
	}
	return env, fields
}

// Connect returns an outside system ready to call: what a parent set for it,
// its secrets, and the HTTP client. The error is outside.ErrNotConfigured,
// naming what is missing, when it is not set up; a handler that needs it
// answers with kit.When(err, outside.ErrNotConfigured, "...").
//
//	conn, err := kit.Connect(ctx, s.deps, "home_assistant")
//	err = conn.HTTP.JSON(ctx, outside.Call{URL: conn.Setting("url") + "/api/states", Bearer: conn.Secret("TOKEN")}, &states)
func Connect(ctx context.Context, d home.Deps, key string) (*outside.Conn, error) {
	integration, ok := IntegrationOf(d, key)
	if !ok {
		return nil, fmt.Errorf("kit: connect %s: no module declares it: %w", key, outside.ErrNotConfigured)
	}
	kept, err := d.DB.Integration(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("kit: connect %s: %w", key, err)
	}
	settings := IntegrationSettings(&integration, kept.Settings)
	if env, fields := IntegrationMissing(d, &integration, settings); len(env)+len(fields) > 0 {
		return nil, fmt.Errorf("kit: connect %s: needs %s: %w", key, strings.Join(append(env, fields...), ", "),
			outside.ErrNotConfigured)
	}
	return outside.NewConn(key, settings, d.Secrets, outside.NewClient(d.Version)), nil
}

// Sync runs one piece of work against an outside system and keeps its state
// in step: what a job that reads from one is built on.
//
//	worker.Job{Name: "calendar.sync", Every: 5 * time.Minute, Run: func(ctx context.Context) error {
//		return kit.Sync(ctx, s.deps, "google_calendar", s.pull)
//	}}
//
// An integration that is not set up is not an error and nothing runs: Admin
// already says what it needs. Otherwise how the run went is recorded for
// Admin; a failure puts one notice up for the parents, however many times it
// repeats, and the next success takes it down. The error comes back wrapped,
// so the job's log line has it.
func Sync(ctx context.Context, d home.Deps, key string, run func(ctx context.Context, conn *outside.Conn) error) error {
	conn, err := Connect(ctx, d, key)
	if errors.Is(err, outside.ErrNotConfigured) {
		return nil
	}
	if err != nil {
		return err
	}
	runErr := run(ctx, conn)
	changed, err := d.DB.IntegrationChecked(ctx, key, failureSentence(runErr))
	if err != nil {
		return fmt.Errorf("kit: sync %s: %w", key, err)
	}
	if changed {
		d.Bus.Publish(ctx, events.Event{Type: "integration.changed", Topics: []string{integrationsTopic}})
	}
	if runErr == nil {
		return Clear(ctx, d, integrationNotice, key)
	}
	integration, _ := IntegrationOf(d, key)
	if _, err := Raise(ctx, d, store.NoticeParams{
		Type: integrationNotice, Subject: key,
		Title: integration.Name + " is not answering", Detail: failureSentence(runErr),
	}); err != nil {
		return err
	}
	return fmt.Errorf("kit: sync %s: %w", key, runErr)
}

// failureSentence says why reaching an outside system failed, for a parent.
// It is one of three fixed sentences: the error itself may name an address
// or quote an answer, and stays in the log.
func failureSentence(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, outside.ErrRefused):
		return "It answered and refused the token it was given."
	case errors.Is(err, outside.ErrUnreachable):
		return "It did not answer."
	default:
		return "The last attempt failed. The server's log says why."
	}
}
