package httpapi

import (
	"context"
	"errors"
	"net/http"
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
// Secrets are not here: they are given to the server in its environment,
// and the most these endpoints say is which variable is missing.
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
		kit.Describe("A value for each of its fields. Its secrets are not set here: they are environment variables "+
			"named INTEGRATION_<KEY>_<NAME>, and the list says which are missing."),
		kit.Tells("integration.changed", "integrations")), s.setIntegration)
	huma.Register(api, kit.Op("check-integration", http.MethodPost, "/integrations/{key}/check",
		"Ask an outside system whether it is answering", "Integrations", auth.CapParent,
		kit.Describe("Answers with the integration as it is afterwards: connected, or failing with why. "+
			"409 when it is not set up or cannot be asked."),
		kit.Touches("integrations")), s.checkIntegration)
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
			"for ten minutes. Answers by sending the browser to Admin."),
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
) wire.Integration {
	settings := kit.IntegrationSettings(i, kept.Settings)
	env, _ := kit.IntegrationMissing(s.home, i, settings)
	out := wire.Integration{
		Key: i.Key, Name: i.Name, Detail: i.Detail, Module: i.Module,
		MissingEnv: env, Fields: make([]wire.IntegrationField, 0, len(i.Fields)),
		CanCheck: i.Check != nil, CheckedAt: kept.CheckedAt, OKAt: kept.OKAt, Failure: kept.Failure,
		Failures: kept.Failures, CanSync: i.Sync != nil, IsPerPerson: i.OAuth != nil,
		Accounts: []wire.IntegrationAccount{}, Holds: s.holds(ctx, i),
	}
	if i.Holds != nil {
		out.HoldsLabel, out.CanOpenHolds = i.Holds.Label, i.Holds.Open != nil
	}
	out.IsShared = i.OAuth != nil && i.OAuth.Shared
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
			Kind: kind,
		})
	}
	for n := range accounts {
		if accounts[n].Key == i.Key {
			out.Accounts = append(out.Accounts, toWireAccount(i, &accounts[n]))
		}
	}
	out.State = kit.IntegrationState(s.home, i, kept, len(out.Accounts))
	if i.Sync != nil && out.State != kit.IntegrationNeedsSetup && out.State != kit.IntegrationNeedsConnecting {
		next := s.home.Clock.Now()
		if kept.CheckedAt != nil {
			next = kept.CheckedAt.Add(kit.SyncEvery(s.home, i))
		}
		out.NextSyncAt = &next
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
	return state == kit.IntegrationReady || state == kit.IntegrationConnected || state == kit.IntegrationFailing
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
		out.Integrations = append(out.Integrations, s.toWireIntegration(ctx, &declared[i], &row, accounts))
	}
	for _, p := range home.PlannedIntegrations() {
		if built[p.Key] {
			continue
		}
		out.Integrations = append(out.Integrations, wire.Integration{
			Key: p.Key, Name: p.Name, Detail: p.Detail, State: kit.IntegrationPlanned,
			MissingEnv: []string{}, Fields: []wire.IntegrationField{}, Accounts: []wire.IntegrationAccount{},
			Holds: []wire.IntegrationHeld{},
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
	return &integrationOutput{Body: s.toWireIntegration(ctx, &declared, &kept, accounts)}, nil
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
	// What was known about reaching it was learned with the old settings.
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
	declared, err := s.declared(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if declared.Check == nil {
		return nil, kit.Fail(ctx, s.log, kit.Refuse(declared.Name+" cannot be asked; it shows as connected once it has synced."))
	}
	return s.tried(ctx, &declared, kit.Check(ctx, s.home, in.Key))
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
	State   string `query:"state" maxLength:"200" doc:"What the parent was sent with."`
	Code    string `query:"code" maxLength:"2000" doc:"What the system gave them to bring back."`
	Error   string `query:"error" maxLength:"200" doc:"Why the system gave nothing, when the parent said no."`
}

type finishAuthorizingOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Status    int
	Location  string `header:"Location"`
}

// finishAuthorizing is where the outside system sends the parent's browser.
// It has no session to go by (the browser came from another site), so the
// state is everything. Whatever happens the browser goes back to Admin,
// which shows how the integration now stands; why it failed is in the log
// and never in the address.
func (s *Server) finishAuthorizing(ctx context.Context, in *finishAuthorizingInput) (*finishAuthorizingOutput, error) {
	back := &finishAuthorizingOutput{Status: http.StatusSeeOther, Location: s.home.PublicURL + "/admin/integrations?connected=" + in.Key}
	failed := &finishAuthorizingOutput{Status: http.StatusSeeOther, Location: s.home.PublicURL + "/admin/integrations?failed=" + in.Key}
	// Whatever happens, the browser has used its value.
	back.SetCookie, failed.SetCookie = s.authorizeCookie("", -1), s.authorizeCookie("", -1)
	if _, err := s.declared(ctx, in.Key); err != nil {
		kit.Log(ctx, s.log).Warn("integration was not authorized", "integration", in.Key, "error", err)
		return failed, nil
	}
	if in.State == "" || in.Code == "" {
		kit.Log(ctx, s.log).Warn("integration was not authorized", "integration", in.Key, "reason", in.Error)
		return failed, nil
	}
	if err := kit.Authorized(ctx, s.home, in.Key, in.State, in.Browser, in.Code); err != nil {
		kit.Log(ctx, s.log).Warn("integration was not authorized", "integration", in.Key, "error", err)
		return failed, nil
	}
	// Read it at once, so the parent comes back to something.
	if err := kit.Sync(ctx, s.home, in.Key, kit.CauseManual); err != nil && !errors.Is(err, outside.ErrNotConfigured) {
		kit.Log(ctx, s.log).Warn("first sync after authorizing failed", "integration", in.Key, "error", err)
	}
	return back, nil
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
