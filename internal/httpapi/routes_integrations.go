package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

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
// No endpoint returns a secret: the most they say is where each stands. A
// parent may type one (secrets/{name}), which the kit seals; the environment
// wins over it.
func (s *Server) registerIntegrations(api huma.API) {
	huma.Register(api, kit.Op("list-integrations", http.MethodGet, "/integrations",
		"Outside systems and whether each is connected", "Integrations", auth.CapParent), s.listIntegrations)
	huma.Register(api, kit.Op("list-connection-states", http.MethodGet, "/integrations/states",
		"Whether each outside system is on, for the wall", "Integrations", auth.CapWall,
		kit.Describe("The same state as the list Admin reads (the same code builds it), cut to the key, the name and the "+
			"state: no settings, accounts or failure text, so any reader may have it. The wall leaves out the "+
			"widgets of a system that is planned, needs_setup or needs_connecting.")), s.listConnectionStates)
	huma.Register(api, kit.Op("set-integration", http.MethodPut, "/integrations/{key}", "Set an outside system up",
		"Integrations", auth.CapParent,
		kit.Describe("A value for each of its fields, and optionally secrets: {NAME: value} for keys typed with "+
			"them. Settings and keys are kept together in one transaction or not at all; a key left out is untouched, "+
			"a key sent with an address change is kept for the new address, and a typed key not sent while the "+
			"address changes is forgotten. A key the environment holds is refused 409, as at "+
			"/integrations/{key}/secrets/{name}, and so is any key when the server has no seal key; 422 for a "+
			"value that is empty, over 4096 characters or has a control or hidden character, and for a name "+
			"the integration does not declare. Values are never logged or returned. Keys can also be set one at a "+
			"time at /integrations/{key}/secrets/{name} or in the environment as INTEGRATION_<KEY>_<NAME>. "+
			"A request that carries any key or changes a field that says where the secrets are sent needs a "+
			"parent's PIN once (see below). When a field that says where the secrets are sent "+
			"changes, the keys typed for it are forgotten and secretsCleared names them. A change to such a "+
			"field, or any key, needs a parent's PIN at an enrolled screen, as typing a key does (403 parent_needed "+
			"without it; a parent signed in through the household's sign-in needs none); a change to any other "+
			"field alone needs none. A save that changes a key or the address runs the check once it is kept, "+
			"and the answer carries what it found; a failed check is not a failed save."),
		kit.Tells("integration.changed", "integrations")), s.setIntegration)
	huma.Register(api, kit.Op("set-integration-secret", http.MethodPut, "/integrations/{key}/secrets/{name}",
		"Type a key for an outside system", "Integrations", auth.CapParent, kit.NeedsPIN(),
		kit.Describe("Keeps an API key or a token a parent typed, sealed with the server's seal key, in place of one "+
			"typed before. It is never sent back, logged or echoed in an error. At an enrolled screen the write "+
			"needs a parent's PIN in X-Parent-Pin even from a parent signed in; without it the answer is 403 "+
			"parent_needed. A parent signed in through the household's sign-in needs none. 404 for a secret the "+
			"integration does not declare; 409 when the environment holds it, or the server has no seal key; "+
			"422 when the value has a control, zero-width or other hidden character (never echoed). "+
			"The check starts over, as after a change of settings: it runs once the key is kept, and the 200 answer is the "+
			"integration as the list shows it, with what the check found. A failed check is not a failed save."),
		kit.Tells("integration.changed", "integrations")), s.setIntegrationSecret)
	huma.Register(api, kit.Op("clear-integration-secret", http.MethodDelete, "/integrations/{key}/secrets/{name}",
		"Clear a key typed for an outside system", "Integrations", auth.CapParent, kit.NeedsPIN(),
		kit.Describe("Forgets a key typed in Admin. The PIN rule is the same as for typing one. 404 for a secret the "+
			"integration does not declare. It works while the environment holds the secret, so a typed one can be "+
			"removed once the environment has it. Clearing one that was not typed is not an error. The 200 answer is "+
			"the integration as the list shows it, checked again once the key is cleared."),
		kit.Tells("integration.changed", "integrations")), s.clearIntegrationSecret)
	huma.Register(api, kit.Op("check-integration", http.MethodPost, "/integrations/{key}/check",
		"Ask an outside system whether it is answering", "Integrations", auth.CapParent,
		kit.Describe("Answers with the integration as it is afterwards: connected, or failing with why. "+
			"409 when it is not set up or cannot be asked."),
		kit.Touches("integrations")), s.checkIntegration)
	huma.Register(api, kit.Op("test-integration", http.MethodPost, "/integrations/{key}/test",
		"Try an outside system once and say what is wrong", "Integrations", auth.CapParent,
		kit.Describe("Runs its check once and answers connected, not_set_up (a key or setting is missing: nothing was "+
			"sent), wrong_key, missing_permission (with the permission's name in missing when the system gave "+
			"it) or unreachable. The state and its time are kept and shown on the integration. No PIN: it changes "+
			"nothing a person sees. 409 when the system cannot be asked; 429 when one is running or the last began under 5 seconds ago."),
		kit.Touches("integrations")), s.testIntegration)
	huma.Register(api, kit.Op("sync-integration", http.MethodPost, "/integrations/{key}/sync",
		"Read from an outside system now", "Integrations", auth.CapParent,
		kit.Describe("Runs its sync without waiting for the timer and answers with the integration as it is "+
			"afterwards. 409 when it is not set up or is not read on a timer, 502 when the system did not answer."),
		kit.Touches("integrations")), s.syncIntegration)
	huma.Register(api, kit.Op("list-integration-choices", http.MethodGet, "/integrations/{key}/fields/{field}/choices",
		"What a choice field can be set to", "Integrations", auth.CapParent,
		kit.Describe("Asks the outside system for the list: which budgets, which calendars. 409 until it is connected.")),
		s.listIntegrationChoices)
	huma.Register(api, kit.Op("open-integration-held", http.MethodGet, "/integrations/{key}/holds/{id}",
		"What is inside one thing an integration has brought in", "Integrations", auth.CapParent,
		kit.Describe("A calendar's events, from what is kept. Nothing is asked of the outside system.")),
		s.openIntegrationHeld)
	huma.Register(api, kit.Op("authorize-integration", http.MethodPost, "/integrations/{key}/authorize",
		"Begin connecting your own account to an outside system", "Integrations", auth.CapParent,
		kit.Describe("Answers with the address to send the signed-in parent to. The system sends them back to "+
			"/integrations/{key}/authorize/callback, which keeps their permission. 409 for a system that is not "+
			"set up or is not connected this way, or when nobody is signed in."),
		kit.Quiet("it only begins: nothing has changed until the parent comes back")), s.authorizeIntegration)
	huma.Register(api, kit.Op("finish-authorizing-integration", http.MethodGet, "/integrations/{key}/authorize/callback",
		"Where an outside system sends a parent back to", "Integrations", auth.CapPublic,
		kit.Describe("Not called by the app. The state it carries and the cookie the browser was given when it began "+
			"together prove who was sent; both must match, and the state is good once, "+
			"for ten minutes. Always answers by sending the browser to Admin, Integrations with connect=done, denied, "+
			"expired or failed and integration=<key>; never the other system's words."),
		kit.Status(http.StatusSeeOther)), s.finishAuthorizing)
	huma.Register(api, kit.Op("disconnect-integration", http.MethodDelete, "/integrations/{key}/accounts/{personId}",
		"Forget a parent's connection to an outside system", "Integrations", auth.CapParent,
		kit.Touches("integrations")), s.disconnectIntegration)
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
func (s *Server) toWireIntegration(
	ctx context.Context, i *home.Integration, kept *store.Integration, accounts []store.IntegrationAccount,
	typed []store.IntegrationSecret,
) wire.Integration {
	settings := kit.IntegrationSettings(i, kept.Settings)
	secrets, states := kit.ResolvedSecrets(s.home, i, typed)
	env, _ := kit.IntegrationMissing(s.home, i, secrets, settings)
	out := wire.Integration{
		Key: i.Key, Name: i.Name, Detail: i.Detail, Module: i.Module,
		MissingEnv: env, Fields: make([]wire.IntegrationField, 0, len(i.Fields)),
		CanCheck: i.Check != nil, CheckedAt: kept.CheckedAt, OKAt: kept.OKAt, Failure: kept.Failure,
		Failures: kept.Failures, FailureKind: kept.FailureKind, FailureMissing: kept.FailureMissing, CanSync: i.Sync != nil, IsPerPerson: i.OAuth != nil,
		Accounts: []wire.IntegrationAccount{}, Holds: s.holds(ctx, i), Secrets: toWireSecrets(states),
	}
	if i.Holds != nil {
		out.HoldsLabel, out.CanOpenHolds = i.Holds.Label, i.Holds.Open != nil
	}
	out.IsShared = i.OAuth != nil && i.OAuth.Shared
	// A secret only the environment may hold is not one a form can offer: it
	// says so itself, and an integration with no other has nothing to type.
	if slices.ContainsFunc(i.Secrets, func(secret home.Secret) bool { return !secret.EnvOnly }) {
		out.CanTypeSecrets = s.home.Outside.CanSeal()
		if !out.CanTypeSecrets {
			out.CannotTypeSecretsBecause = kit.CannotTypeNoSealKey
		}
	}
	if i.OAuth != nil {
		redirect, can, because := kit.OAuthHelp(s.home, i, secrets)
		out.OAuth = &wire.IntegrationOAuth{RedirectURL: redirect, CanConnect: can, CannotConnectBecause: because}
	}
	if out.MissingEnv == nil {
		out.MissingEnv = []string{}
	}
	for _, field := range i.Fields {
		kind := "text"
		if field.Choices != nil {
			kind = "choice"
		}
		out.Fields = append(out.Fields, wire.IntegrationField{
			Key: field.Key, Label: field.Label, Help: field.Help, Value: settings[field.Key], IsRequired: field.Required,
			IsLink: field.Link, IsAddress: isAddress(&field), IsPickedAlone: isPickedAlone(&field), Kind: kind,
		})
		if field.Named != nil {
			if name, count, ok := field.Named(ctx, settings[field.Key]); ok {
				last := &out.Fields[len(out.Fields)-1]
				last.ValueName, last.ValueCount = name, &count
			}
		}
	}
	for n := range accounts {
		if accounts[n].Key == i.Key {
			out.Accounts = append(out.Accounts, toWireAccount(i, &accounts[n]))
		}
	}
	out.State = kit.IntegrationState(s.home, i, secrets, kept, len(out.Accounts))
	if out.State == kit.IntegrationNeedsChoice {
		out.Needs = &wire.IntegrationNeeds{Field: kept.NeedsField, Message: kept.NeedsMessage}
	}
	if i.Hint != nil {
		out.SetupHint = i.Hint(ctx, settings, out.State)
	}
	if i.Sync != nil && out.State != kit.IntegrationNeedsSetup && out.State != kit.IntegrationNeedsConnecting {
		next := s.home.Clock.Now()
		if kept.CheckedAt != nil {
			next = kept.CheckedAt.Add(kit.SyncEvery(s.home, i))
		}
		out.NextSyncAt = &next
	}
	return out
}

// toWireSecrets is where each secret stands. A value is never among it.
func toWireSecrets(states []kit.SecretState) []wire.IntegrationSecret {
	out := make([]wire.IntegrationSecret, 0, len(states))
	for _, st := range states {
		secret := wire.IntegrationSecret{
			Name: st.Name, Label: st.Label, Help: st.Help, IsSet: st.IsSet, Source: st.Source, SetAt: st.SetAt, SetBy: st.SetBy,
			CanType: st.CannotType == "", CannotTypeBecause: st.CannotType,
		}
		if st.Unreadable {
			secret.Failure = "It no longer opens with this server's seal key. Type it again."
		}
		out = append(out, secret)
	}
	return out
}

func toWireHeld(held []home.Held) []wire.IntegrationHeld {
	out := make([]wire.IntegrationHeld, 0, len(held))
	for n := range held {
		out = append(out, wire.IntegrationHeld{
			ID: held[n].ID, Name: held[n].Name, Detail: held[n].Detail, SyncedAt: held[n].SyncedAt,
		})
	}
	return out
}

// holds is what an integration says it has brought in. Admin still opens
// when that cannot be read: it is logged and left out.
func (s *Server) holds(ctx context.Context, i *home.Integration) []wire.IntegrationHeld {
	if i.Holds == nil {
		return []wire.IntegrationHeld{}
	}
	held, err := i.Holds.List(ctx)
	if err != nil {
		kit.Log(ctx, s.log).Warn("what an integration holds could not be read", "integration", i.Key, "error", err)
		return []wire.IntegrationHeld{}
	}
	return toWireHeld(held)
}

type heldInput struct {
	Key string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	ID  string `path:"id" minLength:"1" maxLength:"100" doc:"The id of what it holds."`
}

type heldOutput struct {
	Body wire.IntegrationHeldList
}

func (s *Server) openIntegrationHeld(ctx context.Context, in *heldInput) (*heldOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if declared.Holds == nil || declared.Holds.Open == nil {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	items, err := declared.Holds.Open(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &heldOutput{Body: wire.IntegrationHeldList{Items: toWireHeld(items)}}, nil
}

// toWireAccount is one person's connection. One that was granted less than
// the integration now asks for has to be connected again.
func toWireAccount(i *home.Integration, a *store.IntegrationAccount) wire.IntegrationAccount {
	out := wire.IntegrationAccount{
		PersonID: a.PersonID, AuthorizedAt: a.AuthorizedAt, CheckedAt: a.CheckedAt, OKAt: a.OKAt, Failure: a.Failure,
		Label: a.Label,
	}
	granted := strings.Fields(a.Scopes)
	for _, scope := range i.OAuth.Scopes {
		if !slices.Contains(granted, scope) {
			out.Failure = "It needs connecting again."
		}
	}
	switch {
	case out.Failure != "":
		out.State = kit.IntegrationFailing
	case a.CheckedAt == nil:
		out.State = kit.IntegrationReady
	default:
		out.State = kit.IntegrationConnected
	}
	return out
}

func (s *Server) listIntegrations(ctx context.Context, _ *struct{}) (*integrationsOutput, error) {
	list, err := s.integrationList(ctx)
	if err != nil {
		return nil, err
	}
	return &integrationsOutput{Body: list}, nil
}

type connectionStatesOutput struct {
	Body wire.ConnectionStateList
}

// listConnectionStates is the list Admin reads, cut to key, name and state.
func (s *Server) listConnectionStates(ctx context.Context, _ *struct{}) (*connectionStatesOutput, error) {
	list, err := s.integrationList(ctx)
	if err != nil {
		return nil, err
	}
	out := &connectionStatesOutput{Body: wire.ConnectionStateList{States: make([]wire.ConnectionState, 0, len(list.Integrations))}}
	for i := range list.Integrations {
		state := wire.ConnectionState{Key: list.Integrations[i].Key, Name: list.Integrations[i].Name, State: list.Integrations[i].State}
		if !isOn(state.State) {
			sample, err := s.holdsSample(ctx, state.Key)
			if err != nil {
				return nil, err
			}
			state.Sample = sample
		}
		out.Body.States = append(out.Body.States, state)
	}
	return out, nil
}

// isOn is whether a connection is set up: the wall's own reading of it.
func isOn(state string) bool {
	return state == kit.IntegrationReady || state == kit.IntegrationConnected || state == kit.IntegrationFailing ||
		state == kit.IntegrationNeedsChoice
}

// holdsSample is whether the module of an integration holds only seeded rows.
func (s *Server) holdsSample(ctx context.Context, key string) (bool, error) {
	for i := range s.home.Src.Integrations {
		if d := &s.home.Src.Integrations[i]; d.Key == key && d.Sample != nil {
			held, err := d.Sample(ctx)
			if err != nil {
				return false, kit.Fail(ctx, s.log, err)
			}
			return held, nil
		}
	}
	return false, nil
}

// integrationList is every integration of a module that is on, then what is planned.
func (s *Server) integrationList(ctx context.Context) (wire.IntegrationList, error) {
	kept, err := s.db.Integrations(ctx)
	if err != nil {
		return wire.IntegrationList{}, kit.Fail(ctx, s.log, err)
	}
	accounts, err := s.db.IntegrationAccounts(ctx, "")
	if err != nil {
		return wire.IntegrationList{}, kit.Fail(ctx, s.log, err)
	}
	typed, err := s.db.IntegrationSecrets(ctx, "")
	if err != nil {
		return wire.IntegrationList{}, kit.Fail(ctx, s.log, err)
	}
	declared := s.home.Src.Integrations
	out := wire.IntegrationList{Integrations: make([]wire.Integration, 0, len(declared))}
	built := map[string]bool{}
	for i := range declared {
		on, err := s.mods.Enabled(ctx, declared[i].Module)
		if err != nil {
			return wire.IntegrationList{}, kit.Fail(ctx, s.log, err)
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
		out.Integrations = append(out.Integrations, s.toWireIntegration(ctx, &declared[i], &row, accounts, typed))
	}
	for _, p := range home.PlannedIntegrations() {
		if built[p.Key] {
			continue
		}
		out.Integrations = append(out.Integrations, wire.Integration{
			Key: p.Key, Name: p.Name, Detail: p.Detail, State: kit.IntegrationPlanned,
			MissingEnv: []string{}, Fields: []wire.IntegrationField{}, Accounts: []wire.IntegrationAccount{},
			Holds: []wire.IntegrationHeld{}, Secrets: []wire.IntegrationSecret{},
		})
	}
	return out, nil
}

// declared finds an integration by its key. One no module declares, and one
// whose module is switched off, are both not found: every endpoint for one
// integration starts here, so a module that is off reaches nothing.
func (s *Server) declared(ctx context.Context, key string) (home.Integration, error) {
	found, ok := kit.IntegrationOf(s.home, key)
	if !ok {
		return home.Integration{}, store.ErrNotFound
	}
	on, err := s.mods.Enabled(ctx, found.Module)
	if err != nil {
		return home.Integration{}, err
	}
	if !on {
		return home.Integration{}, store.ErrNotFound
	}
	return found, nil
}

// integration answers with one declared integration as it now is, or 404
// for a key no module declares.
func (s *Server) integration(ctx context.Context, key string) (*integrationOutput, error) {
	declared, err := s.declared(ctx, key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	kept, err := s.db.Integration(ctx, key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	accounts, err := s.db.IntegrationAccounts(ctx, key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	typed, err := s.db.IntegrationSecrets(ctx, key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &integrationOutput{Body: s.toWireIntegration(ctx, &declared, &kept, accounts, typed)}, nil
}

func (s *Server) setIntegration(ctx context.Context, in *setIntegrationInput) (*integrationOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	settings := map[string]string{}
	for _, field := range declared.Fields {
		value := strings.TrimSpace(in.Body.Settings[field.Key])
		if len(value) > 500 {
			return nil, kit.Fail(ctx, s.log, kit.Invalid(field.Label+" is too long."))
		}
		if value != "" {
			settings[field.Key] = value
		}
	}
	for key := range in.Body.Settings {
		if _, known := settings[key]; !known && strings.TrimSpace(in.Body.Settings[key]) != "" {
			if !hasField(&declared, key) {
				return nil, kit.Fail(ctx, s.log, kit.Invalid("That integration has no such setting."))
			}
		}
	}
	values := make(map[string]outside.Secret, len(in.Body.Secrets))
	for name, value := range in.Body.Secrets {
		values[name] = outside.NewSecret(value)
		in.Body.Secrets[name] = ""
	}
	sealed, err := kit.SealSecrets(s.home, &declared, values)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			err = kit.Invalid("That integration has no such key.")
		}
		return nil, kit.Fail(ctx, s.log, secretRefusal(err))
	}
	var by *int64
	if who, ok := kit.Actor(ctx); ok {
		by = &who
	}
	before, err := s.db.Integration(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// A field that checks its value asks the system with the address and
	// key kept now, so it cannot be saved in the same request as a new
	// address or a new key: both are refused alike, and nothing is stored.
	if err := s.validFields(ctx, &declared, before.Settings, settings, len(sealed) > 0); err != nil {
		return nil, err
	}
	// What is kept is read under a lock on the row, in the same transaction
	// that writes, so a key typed at the same instant waits for it. A change
	// of an address field, or any key sent, needs the PIN, asked once and
	// decided there too, against what is really kept: it cannot be skipped
	// by a request that raced another. Settings and keys are kept together
	// or not at all.
	cleared, err := s.db.IntegrationSetWith(ctx, in.Key, settings, sealed, by, func(kept map[string]string) (bool, error) {
		moved := addressMoved(&declared, kit.IntegrationSettings(&declared, kept), kit.IntegrationSettings(&declared, settings))
		if !moved && len(sealed) == 0 {
			return false, nil
		}
		return moved, kit.RequirePIN(ctx)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// Kept: the module that declares it is told, whatever it was that changed.
	kit.Changed(ctx, s.home, in.Key)
	if err := kit.SecretsCleared(ctx, s.home, &declared, cleared); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	names := make([]string, 0, len(sealed))
	for _, secret := range sealed {
		names = append(names, secret.Name)
	}
	if err := kit.SecretsSet(ctx, s.home, &declared, names); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// What was known about reaching it was learned with the old settings.
	if err := kit.Clear(ctx, s.home, "admin.integration", in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// A setting the sync reads has changed: read at once, so the screens
	// move to it now and not at the next timer. The sync keeps what it kept
	// until it has read the new one, and says why when it cannot.
	resynced := declared.Sync != nil && resyncs(&declared, before.Settings, settings)
	if resynced {
		if err := kit.Sync(ctx, s.home, in.Key, kit.CauseManual); err != nil && !errors.Is(err, outside.ErrNotConfigured) {
			kit.Log(ctx, s.log).Warn("sync after a setting changed failed", "integration", in.Key, "error", err)
		}
	}
	// A new key or address is asked about now, after it is kept, so the card
	// is right at once. A sync that just ran has already said.
	if !resynced && (len(sealed) > 0 || addressMoved(&declared, kit.IntegrationSettings(&declared, before.Settings), kit.IntegrationSettings(&declared, settings))) {
		s.recheck(ctx, &declared)
	}
	out, err := s.integration(ctx, in.Key)
	if err != nil {
		return nil, err
	}
	out.Body.SecretsCleared = cleared
	return out, nil
}

// validFields asks each field that checks its value (Field.Valid) about a
// value that is new and not empty, before anything is stored. A value the
// field refuses is a 422 with its sentence. A request that also moves the
// address or sends keys is refused the same way (keysSent): the check would
// be made with what is kept, not with what the request carries.
func (s *Server) validFields(ctx context.Context, i *home.Integration, kept, settings map[string]string, keysSent bool) error {
	for _, field := range i.Fields {
		value := settings[field.Key]
		if !isPickedAlone(&field) || value == "" || value == strings.TrimSpace(kept[field.Key]) {
			continue
		}
		if keysSent || addressMoved(i, kit.IntegrationSettings(i, kept), kit.IntegrationSettings(i, settings)) {
			return kit.Fail(ctx, s.log, kit.Invalid("Save the address first, then choose "+strings.ToLower(field.Label)+"."))
		}
		conn, err := kit.Connect(ctx, s.home, i.Key)
		if err == nil {
			err = field.Valid(ctx, conn, value)
		}
		var refused home.Refused
		switch {
		case err == nil:
		case errors.As(err, &refused):
			return kit.Fail(ctx, s.log, kit.Invalid(refused.Msg))
		case errors.Is(err, outside.ErrNotConfigured):
			return kit.Fail(ctx, s.log, kit.Invalid("Set up "+i.Name+" first, then choose "+strings.ToLower(field.Label)+"."))
		default:
			kit.Log(ctx, s.log).Warn("integration could not check a setting", "integration", i.Key, "field", field.Key, "error", err)
			return kit.Fail(ctx, s.log, kit.Invalid(i.Name+" did not answer, so "+strings.ToLower(field.Label)+" could not be checked. Try again in a moment."))
		}
	}
	return nil
}

// resyncs reports whether a field that asks for a sync (Field.Resync) has a
// different value now.
func resyncs(i *home.Integration, before, after map[string]string) bool {
	for _, field := range i.Fields {
		if field.Resync && strings.TrimSpace(before[field.Key]) != after[field.Key] {
			return true
		}
	}
	return false
}

// isAddress reports whether the platform treats a field as the one that says
// where the secrets are sent: marked Address, or keyed "address". Changing it
// clears the typed keys and asks for the PIN, and the wire says it as
// isAddress, from this one function.
func isAddress(field *home.Field) bool { return field.Address || field.Key == "address" }

// isPickedAlone reports whether a field checks its value (Field.Valid) and so
// is refused in the same save as a new address or a key (validFields).
func isPickedAlone(field *home.Field) bool { return field.Valid != nil }

// addressMoved reports whether a field that says where the secrets are sent
// (marked Address, or keyed "address") has a different value now.
func addressMoved(i *home.Integration, before, after map[string]string) bool {
	for _, field := range i.Fields {
		if isAddress(&field) && before[field.Key] != after[field.Key] {
			return true
		}
	}
	return false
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
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if declared.Check == nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" cannot be asked; it shows as connected once it has synced."))
	}
	return s.tried(ctx, &declared, kit.Check(ctx, s.home, in.Key))
}

type integrationTestOutput struct {
	Body wire.IntegrationTest
}

// testIntegration runs the check once and says which of a few things is
// wrong. kit.Check records it as any check, so what it found is kept and
// shown with the integration. A failure is the answer, not an error.
func (s *Server) testIntegration(ctx context.Context, in *integrationKey) (*integrationTestOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if declared.Check == nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" cannot be asked; it shows as connected once it has synced."))
	}
	if sentence := s.tests.begin(in.Key, s.home.Clock.Now()); sentence != "" {
		return nil, kit.Fail(ctx, s.log, kit.TryLater(sentence))
	}
	defer s.tests.end(in.Key)
	out := wire.IntegrationTest{State: "connected", At: s.home.Clock.Now()}
	switch err := kit.Check(ctx, s.home, in.Key); {
	case err == nil:
		// A check that found a choice to make is not a failure: it is kept.
		kept, err := s.home.DB.Integration(ctx, in.Key)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		if kept.NeedsField != "" {
			out.State = "needs_choice"
			out.Needs = &wire.IntegrationNeeds{Field: kept.NeedsField, Message: kept.NeedsMessage}
		}
	case errors.Is(err, outside.ErrNotConfigured):
		out.State = "not_set_up"
	case errors.Is(err, store.ErrNotFound) || kit.ClientLeft(ctx, err):
		return nil, kit.Fail(ctx, s.log, err)
	default:
		out.State, out.Missing = kit.FailureOf(&declared, err)
	}
	return &integrationTestOutput{Body: out}, nil
}

func (s *Server) syncIntegration(ctx context.Context, in *integrationKey) (*integrationOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if declared.Sync == nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" is not read on a timer, so there is nothing to sync."))
	}
	return s.tried(ctx, &declared, kit.Sync(ctx, s.home, in.Key, kit.CauseManual))
}

// tried answers a check or a sync a parent asked for. Not being set up is a
// refusal, and a system that did not answer is a 502: it has been recorded
// either way, and the list says why when it is read again.
func (s *Server) tried(ctx context.Context, declared *home.Integration, err error) (*integrationOutput, error) {
	if errors.Is(err, outside.ErrNotConfigured) {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" is not set up yet."))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.integration(ctx, declared.Key)
}

type integrationChoicesInput struct {
	Key   string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	Field string `path:"field" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The field's key."`
}

type integrationChoicesOutput struct {
	Body wire.IntegrationChoiceList
}

func (s *Server) listIntegrationChoices(ctx context.Context, in *integrationChoicesInput) (*integrationChoicesOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	choices, err := kit.Choices(ctx, s.home, in.Key, in.Field)
	if err != nil {
		if errors.Is(err, outside.ErrNotConfigured) {
			return nil, kit.Fail(ctx, s.log, kit.Refuse("Connect "+declared.Name+" first, then choose."))
		}
		if !errors.Is(err, store.ErrNotFound) {
			kit.Log(ctx, s.log).Warn("integration gave no choices", "integration", in.Key, "field", in.Field, "error", err)
			return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" did not answer with the list. Try again in a moment."))
		}
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &integrationChoicesOutput{Body: wire.IntegrationChoiceList{Choices: make([]wire.IntegrationChoice, 0, len(choices))}}
	for _, choice := range choices {
		out.Body.Choices = append(out.Body.Choices, wire.IntegrationChoice{Value: choice.Value, Label: choice.Label})
	}
	return out, nil
}

type authorizeOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      wire.IntegrationAuthorize
}

// authorizeCookieName is the cookie that ties a connecting link to the
// browser that asked for it.
const authorizeCookieName = "hd_oauth"

// authorizeCookie holds the value that must come back with the state. It is
// only ever sent to the integrations routes, and lasts as long as the state.
func (s *Server) authorizeCookie(value string, maxAge int) string {
	return (&http.Cookie{ //nolint:gosec // G124: Secure follows PUBLIC_URL, as the kiosk may be on plain HTTP; HttpOnly and SameSite are set
		Name:     authorizeCookieName,
		Value:    value,
		Path:     "/api/v1/integrations/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.home.PublicURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	}).String()
}

type authorizeInput struct {
	Key string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	// Body may be left out: the account is then the asking parent's own.
	Body *wire.IntegrationAuthorizeInput `required:"false"`
}

func (s *Server) authorizeIntegration(ctx context.Context, in *authorizeInput) (*authorizeOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// A parent connects an account for any profile: whoever signs in at the
	// outside system is the one giving the permission.
	var personID int64
	if in.Body != nil && in.Body.PersonID != nil {
		person, err := s.db.PersonGet(ctx, *in.Body.PersonID)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		if declared.OAuth != nil && declared.OAuth.Shared && person.Role != auth.RoleParent {
			// One connection serves the household, and it is a parent's.
			return nil, kit.Fail(ctx, s.log, kit.Refuse("The budget is connected by a parent."))
		}
		personID = person.ID
	} else if actor, ok := kit.Actor(ctx); ok {
		personID = actor
	} else {
		return nil, kit.Fail(ctx, s.log, kit.Refuse("Say whose account this is."))
	}
	address, browser, err := kit.Authorize(ctx, s.home, in.Key, personID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, kit.When(err, outside.ErrNotConfigured, declared.Name+" is not set up to be connected yet."))
	}
	return &authorizeOutput{
		SetCookie: s.authorizeCookie(browser, int(authorizeCookieAge.Seconds())),
		Body:      wire.IntegrationAuthorize{URL: address},
	}, nil
}

// authorizeCookieAge matches how long a state lasts.
const authorizeCookieAge = 10 * time.Minute

type finishAuthorizingInput struct {
	Browser string `cookie:"hd_oauth" doc:"What the browser that began was given."`
	Key     string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	// State, Code and Error carry no limits here for the same reason; the
	// handler treats what is too long as a failure.
	State string `query:"state" doc:"What the parent was sent with."`
	Code  string `query:"code" doc:"What the system gave them to bring back."`
	Error string `query:"error" doc:"Why the system gave nothing, when the parent said no."`
}

type finishAuthorizingOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Status    int
	Location  string `header:"Location"`
}

// How a connecting attempt ended, as Admin is told in the address.
const (
	connectDone    = "done"
	connectDenied  = "denied"
	connectExpired = "expired"
	connectFailed  = "failed"
)

var integrationKeyShape = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// backToAdmin is where the browser lands whatever happened: Admin,
// Integrations, with how it ended and which integration. Never anything the
// other system said.
func (s *Server) backToAdmin(key, outcome string) *finishAuthorizingOutput {
	q := url.Values{"connect": {outcome}}
	if integrationKeyShape.MatchString(key) {
		q.Set("integration", key)
	}
	return &finishAuthorizingOutput{
		Status: http.StatusSeeOther, Location: s.home.PublicURL + "/admin/integrations?" + q.Encode(),
		// Whatever happens, the browser has used its value.
		SetCookie: s.authorizeCookie("", -1),
	}
}

// finishAuthorizing is where the outside system sends the parent's browser.
// It has no session to go by (the browser came from another site), so the
// state is everything. Whatever happens the browser goes back to Admin,
// which shows how the integration now stands; why it failed is in the log
// and never in the address.
func (s *Server) finishAuthorizing(ctx context.Context, in *finishAuthorizingInput) (*finishAuthorizingOutput, error) {
	fail := func(outcome string, err error) (*finishAuthorizingOutput, error) {
		kit.Log(ctx, s.log).Warn("integration was not authorized", "integration", in.Key, "outcome", outcome, "error", err)
		return s.backToAdmin(in.Key, outcome), nil
	}
	if !integrationKeyShape.MatchString(in.Key) {
		return fail(connectFailed, errors.New("httpapi: not an integration key"))
	}
	if _, err := s.declared(ctx, in.Key); err != nil {
		return fail(connectFailed, err)
	}
	if len(in.State) > 200 || len(in.Code) > 2000 || len(in.Error) > 200 {
		return fail(connectFailed, errors.New("httpapi: the answer was longer than any real one"))
	}
	if in.Error != "" {
		// The system's words stay out of the log too: only that it said no.
		if in.Error == "access_denied" {
			return fail(connectDenied, errors.New("the parent said no"))
		}
		return fail(connectFailed, errors.New("the system gave an error"))
	}
	if in.State == "" || in.Code == "" {
		return fail(connectFailed, errors.New("no state or code came back"))
	}
	if err := kit.Authorized(ctx, s.home, in.Key, in.State, in.Browser, in.Code); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fail(connectExpired, err)
		}
		return fail(connectFailed, err)
	}
	// Read it at once, so the parent comes back to something.
	if err := kit.Sync(ctx, s.home, in.Key, kit.CauseManual); err != nil && !errors.Is(err, outside.ErrNotConfigured) {
		kit.Log(ctx, s.log).Warn("first sync after authorizing failed", "integration", in.Key, "error", err)
	}
	return s.backToAdmin(in.Key, connectDone), nil
}

type disconnectInput struct {
	Key      string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	PersonID int64  `path:"personId" minimum:"1" doc:"Whose connection to forget."`
}

func (s *Server) disconnectIntegration(ctx context.Context, in *disconnectInput) (*integrationOutput, error) {
	if _, err := s.declared(ctx, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := kit.Disconnect(ctx, s.home, in.Key, in.PersonID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return s.integration(ctx, in.Key)
}

type integrationSecretInput struct {
	Key  string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	Name string `path:"name" pattern:"^[A-Z][A-Z0-9_]{0,39}$" doc:"The secret's name, such as API_KEY."`
}

type setIntegrationSecretInput struct {
	Key  string `path:"key" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"The integration's key."`
	Name string `path:"name" pattern:"^[A-Z][A-Z0-9_]{0,39}$" doc:"The secret's name, such as API_KEY."`
	Body wire.IntegrationSecretInput
}

// setIntegrationSecret keeps a key a parent typed. The value goes from the
// body into a Secret, which never prints, and from there only to the seal.
// The answer is the integration after the check that follows the save.
func (s *Server) setIntegrationSecret(ctx context.Context, in *setIntegrationSecretInput) (*integrationOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	value := outside.NewSecret(in.Body.Value)
	in.Body.Value = ""
	if err := kit.SetSecret(ctx, s.home, &declared, in.Name, value); err != nil {
		return nil, kit.Fail(ctx, s.log, secretRefusal(err))
	}
	s.recheck(ctx, &declared)
	return s.integration(ctx, in.Key)
}

func (s *Server) clearIntegrationSecret(ctx context.Context, in *integrationSecretInput) (*integrationOutput, error) {
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := kit.ClearSecret(ctx, s.home, &declared, in.Name); err != nil {
		return nil, kit.Fail(ctx, s.log, secretRefusal(err))
	}
	s.recheck(ctx, &declared)
	return s.integration(ctx, in.Key)
}

// recheckWithin is how long a check after a save may take. Past it the save
// stands and the card shows what was kept.
const recheckWithin = 8 * time.Second

// recheck runs the integration's check once after a key or an address was
// kept, through the same limit and code as POST /integrations/{key}/test, so
// the answer shows the new state. It runs after the commit: nothing is held
// while it waits. What it finds is kept as any check; a failure or a limit is
// not an error here, because the save has stood.
func (s *Server) recheck(ctx context.Context, declared *home.Integration) {
	if declared.Check == nil {
		return
	}
	if sentence := s.tests.begin(declared.Key, s.home.Clock.Now()); sentence != "" {
		return
	}
	defer s.tests.end(declared.Key)
	ctx, cancel := context.WithTimeout(ctx, recheckWithin)
	defer cancel()
	err := kit.Check(ctx, s.home, declared.Key)
	switch {
	case errors.Is(err, outside.ErrNotConfigured):
		// Nothing was sent, so it does not count as a test just run: the
		// next save, such as the key after the address, is checked.
		s.tests.skip(declared.Key)
	case err != nil:
		// The failure is kept and shown on the card; this is only for the log.
		kit.Log(ctx, s.log).Debug("check after a save did not pass", "integration", declared.Key, "error", err)
	}
}

// secretRefusal says in a sentence why a typed key cannot be kept or cleared.
func secretRefusal(err error) error {
	switch {
	case errors.Is(err, kit.ErrSecretInEnvironment):
		return kit.Refuse("It is set in the environment, which wins. Change it there.")
	case errors.Is(err, kit.ErrSecretEnvironmentOnly):
		return kit.Refuse("It can only be set in the environment. Set it there.")
	case errors.Is(err, kit.ErrSecretSize):
		return kit.Invalid("A key is 1 to 4096 characters.")
	case errors.Is(err, kit.ErrSecretInvalid):
		return kit.Invalid("A key cannot have line breaks or other hidden characters. Type it again.")
	case errors.Is(err, kit.ErrNoSealKey):
		return kit.Refuse("Keys cannot be kept here until the server has a seal key (" + outside.SealKeyEnv + ").")
	default:
		return err
	}
}
