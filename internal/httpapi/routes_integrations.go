package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerIntegrations wires Admin's view of the outside systems: what each
// module declared, what a parent has set for it, and whether it answers.
// Secrets are not here: they are given to the server in its environment,
// and the most these endpoints say is which variable is missing.
func (s *Server) registerIntegrations(api huma.API) {
	huma.Register(api, kit.Op("list-integrations", http.MethodGet, "/integrations",
		"Outside systems and whether each is connected", "Integrations", auth.CapParent), s.listIntegrations)
	huma.Register(api, kit.Op("set-integration", http.MethodPut, "/integrations/{key}", "Set an outside system up",
		"Integrations", auth.CapParent,
		kit.Describe("A value for each of its fields. Its secrets are not set here: they are environment variables "+
			"named INTEGRATION_<KEY>_<NAME>, and the list says which are missing."),
		kit.Tells("integration.changed", "integrations")), s.setIntegration)
	huma.Register(api, kit.Op("check-integration", http.MethodPost, "/integrations/{key}/check",
		"Ask an outside system whether it is answering", "Integrations", auth.CapParent,
		kit.Describe("Answers with the integration as it is afterwards: connected, or failing with why. "+
			"409 when it is not set up or cannot be asked."),
		kit.Touches("integrations")), s.checkIntegration)
}

type integrationsOutput struct {
	Body wire.IntegrationList
}

type integrationOutput struct {
	Body wire.Integration
}

type integrationKey struct {
	Key string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
}

type setIntegrationInput struct {
	Key  string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	Body wire.IntegrationInput
}

// toWireIntegration is one declared integration with what is kept for it.
func (s *Server) toWireIntegration(i *home.Integration, kept *store.Integration) wire.Integration {
	settings := kit.IntegrationSettings(i, kept.Settings)
	env, fields := kit.IntegrationMissing(s.home, i, settings)
	out := wire.Integration{
		Key: i.Key, Name: i.Name, Detail: i.Detail, Module: i.Module,
		MissingEnv: env, Fields: make([]wire.IntegrationField, 0, len(i.Fields)),
		CanCheck: i.Check != nil, CheckedAt: kept.CheckedAt, OKAt: kept.OKAt, Failure: kept.Failure,
	}
	if out.MissingEnv == nil {
		out.MissingEnv = []string{}
	}
	for _, field := range i.Fields {
		out.Fields = append(out.Fields, wire.IntegrationField{
			Key: field.Key, Label: field.Label, Help: field.Help, Value: settings[field.Key], IsRequired: field.Required,
		})
	}
	switch {
	case len(env)+len(fields) > 0:
		out.State = kit.IntegrationNeedsSetup
	case kept.CheckedAt == nil:
		out.State = kit.IntegrationReady
	case kept.Failure != "":
		out.State = kit.IntegrationFailing
	default:
		out.State = kit.IntegrationConnected
	}
	return out
}

func (s *Server) listIntegrations(ctx context.Context, _ *struct{}) (*integrationsOutput, error) {
	kept, err := s.db.Integrations(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	declared := s.home.Src.Integrations
	out := &integrationsOutput{Body: wire.IntegrationList{Integrations: make([]wire.Integration, 0, len(declared))}}
	built := map[string]bool{}
	for i := range declared {
		on, err := s.mods.Enabled(ctx, declared[i].Module)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		built[declared[i].Key] = true
		if !on {
			// A module that is switched off uses nothing.
			continue
		}
		row, ok := kept[declared[i].Key]
		if !ok {
			row = store.Integration{Key: declared[i].Key}
		}
		out.Body.Integrations = append(out.Body.Integrations, s.toWireIntegration(&declared[i], &row))
	}
	for _, p := range home.PlannedIntegrations() {
		if built[p.Key] {
			continue
		}
		out.Body.Integrations = append(out.Body.Integrations, wire.Integration{
			Key: p.Key, Name: p.Name, Detail: p.Detail, State: kit.IntegrationPlanned,
			MissingEnv: []string{}, Fields: []wire.IntegrationField{},
		})
	}
	return out, nil
}

// integration answers with one declared integration as it now is, or 404
// for a key no module declares.
func (s *Server) integration(ctx context.Context, key string) (*integrationOutput, error) {
	declared, ok := kit.IntegrationOf(s.home, key)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	kept, err := s.db.Integration(ctx, key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &integrationOutput{Body: s.toWireIntegration(&declared, &kept)}, nil
}

func (s *Server) setIntegration(ctx context.Context, in *setIntegrationInput) (*integrationOutput, error) {
	declared, ok := kit.IntegrationOf(s.home, in.Key)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	settings := map[string]string{}
	for _, field := range declared.Fields {
		value := strings.TrimSpace(in.Body.Settings[field.Key])
		if len(value) > 500 {
			return nil, kit.Invalid(field.Label + " is too long.")
		}
		if value != "" {
			settings[field.Key] = value
		}
	}
	for key := range in.Body.Settings {
		if _, known := settings[key]; !known && strings.TrimSpace(in.Body.Settings[key]) != "" {
			if !hasField(&declared, key) {
				return nil, kit.Invalid(declared.Name + " has no setting called " + key + ".")
			}
		}
	}
	if err := s.db.IntegrationSet(ctx, in.Key, settings); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// What was known about reaching it was learnt with the old settings.
	if err := kit.Clear(ctx, s.home, "admin.integration", in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.integration(ctx, in.Key)
}

func hasField(i *home.Integration, key string) bool {
	for _, field := range i.Fields {
		if field.Key == key {
			return true
		}
	}
	return false
}

func (s *Server) checkIntegration(ctx context.Context, in *integrationKey) (*integrationOutput, error) {
	declared, ok := kit.IntegrationOf(s.home, in.Key)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	if declared.Check == nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" cannot be asked; it shows as connected once it has synced."))
	}
	if _, err := kit.Connect(ctx, s.home, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, kit.When(err, outside.ErrNotConfigured, declared.Name+" is not set up yet."))
	}
	// A failure is the answer, not an error: it is recorded, and the
	// integration comes back saying why.
	if err := kit.Sync(ctx, s.home, in.Key, declared.Check); err != nil {
		kit.Log(ctx, s.log).Warn("integration check failed", "integration", in.Key, "error", err)
	}
	return s.integration(ctx, in.Key)
}
