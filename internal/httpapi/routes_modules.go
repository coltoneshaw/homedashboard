package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/kit"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerModules wires which parts of the dashboard this family has on.
func (s *Server) registerModules(api huma.API) {
	huma.Register(api, kit.Op("list-modules", http.MethodGet, "/modules", "The parts of the dashboard, on or off",
		"Modules", auth.CapWall,
		kit.Describe("Each with the pages of it that whoever asks may open. A page is a thing a parent can show to "+
			"some of the family (Admin, Visibility): a parent is sent every page, a child theirs, and a screen with "+
			"nobody signed in only what is for everyone. A page that is left out is not in the dock and its address "+
			"is not a page.")), s.listModules)
	huma.Register(api, kit.Op("update-module", http.MethodPut, "/modules/{id}", "Switch a module on or off",
		"Modules", auth.CapParent,
		kit.Describe("A module that is off leaves the dock, its pages do not open and its tiles are not drawn. "+
			"Its data is kept. Today, People and Admin cannot be switched off."), kit.Tells("module.updated", "modules", "todos", "people")), s.updateModule)
	huma.Register(api, kit.Op("get-module-settings", http.MethodGet, "/modules/{id}/settings",
		"What a parent has set for a module", "Modules", auth.CapWall,
		kit.Describe("One JSON object whose shape is the module's own. A module nothing has been set for answers `{}`. "+
			"A parent is sent all of it; anyone else only the keys the module lists as everyone's, which for most "+
			"modules is none.")),
		s.getModuleSettings)
	huma.Register(api, kit.Op("update-module-settings", http.MethodPut, "/modules/{id}/settings",
		"Set a module's settings", "Modules", auth.CapParent,
		kit.Describe("Replaces the whole object, except that `phone`, which of the module's notices go to phones, is kept when it is left out. "+
			"It is for configuration that does not deserve a table of its own."), kit.Tells("module.settings.updated", "modules", "push")),
		s.updateModuleSettings)
}

type moduleListOutput struct {
	Body wire.ModuleList
}

// listed is whether this build names the module to anyone: a dev-only
// module is named only by a dev build.
func (s *Server) listed(m *modules.Module) bool {
	return !m.DevOnly || s.version == modules.DevVersion
}

func (s *Server) moduleList(ctx context.Context) (wire.ModuleList, error) {
	switches, err := home.Switches(ctx, s.mods.Deps())
	if err != nil {
		return wire.ModuleList{}, err
	}
	// Which pages there are is cut down to what whoever asks may see.
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return wire.ModuleList{}, err
	}
	// Every page and every tied widget is asked about by a page's chain.
	if err := sight.Prepare(s.mods.SightChains()...); err != nil {
		return wire.ModuleList{}, err
	}
	all := s.mods.All()
	// A parent is sent the widgets of a module that is off as well; anyone
	// else only those of a module that is on, as they are sent only its pages.
	shown := func(m *modules.Module) bool {
		return s.listed(m) && (sight.Parent() || moduleOn(*m, switches))
	}
	out := wire.ModuleList{Modules: make([]wire.Module, 0, len(all)), Widgets: s.mods.WidgetsFor(sight, shown)}
	for i := range all {
		m := &all[i]
		if !s.listed(m) {
			continue
		}
		enabled, switched := switches[m.ID]
		each := wire.Module{
			ID:        m.ID,
			Name:      m.Name,
			About:     m.About,
			IsEnabled: m.Core || !switched || enabled,
			IsCore:    m.Core,
			Pages:     []string{},
		}
		if each.IsEnabled {
			each.Pages = m.PagesFor(sight)
		}
		out.Modules = append(out.Modules, each)
	}
	return out, nil
}

func (s *Server) listModules(ctx context.Context, _ *struct{}) (*moduleListOutput, error) {
	list, err := s.moduleList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &moduleListOutput{Body: list}, nil
}

type updateModuleInput struct {
	ID   string `path:"id" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"The module, such as meals"`
	Body wire.ModuleInput
}

func (s *Server) updateModule(ctx context.Context, in *updateModuleInput) (*moduleListOutput, error) {
	m, ok := s.mods.Find(in.ID)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	if m.Core && !in.Body.IsEnabled {
		return nil, kit.Fail(ctx, s.log, home.Refused{Msg: m.Name + " cannot be switched off"})
	}
	if err := s.mods.Switch(ctx, m.ID, in.Body.IsEnabled); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if !in.Body.IsEnabled {
		// What it was failing to reach no longer wants a parent's attention.
		for i := range s.home.Src.Integrations {
			if s.home.Src.Integrations[i].Module != m.ID {
				continue
			}
			if err := kit.Clear(ctx, s.home, "admin.integration", s.home.Src.Integrations[i].Key); err != nil {
				return nil, kit.Fail(ctx, s.log, err)
			}
		}
	}
	list, err := s.moduleList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &moduleListOutput{Body: list}, nil
}

// maxModuleSettings is the most JSON one module may keep as settings. The
// schema holds a looser bound on the stored size.
const maxModuleSettings = 8192

type moduleSettingsInput struct {
	ID string `path:"id" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"The module, such as meals"`
}

type moduleSettingsOutput struct {
	Body wire.ModuleSettings
}

func (s *Server) getModuleSettings(ctx context.Context, in *moduleSettingsInput) (*moduleSettingsOutput, error) {
	m, ok := s.mods.Find(in.ID)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	settings, err := s.db.ModuleSettings(ctx, m.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if !sight.Parent() {
		// A module that is switched off lists nothing, as with what else it offers.
		open := m.OpenSettings
		if on, err := s.mods.Enabled(ctx, m.ID); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		} else if !on {
			open = nil
		}
		if settings, err = onlyKeys(settings, open); err != nil {
			return nil, kit.Fail(ctx, s.log, fmt.Errorf("httpapi: module settings: %w", err))
		}
	}
	return &moduleSettingsOutput{Body: wire.ModuleSettings{Settings: settings}}, nil
}

// onlyKeys is the object with just the named keys: `{}` for none, and for
// anything that is not an object.
func onlyKeys(raw json.RawMessage, keys []string) (json.RawMessage, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		object = nil // not an object: nothing in it is anyone's
	}
	kept := make(map[string]json.RawMessage, len(keys))
	for _, k := range keys {
		if v, ok := object[k]; ok {
			kept[k] = v
		}
	}
	out, err := json.Marshal(kept)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type updateModuleSettingsInput struct {
	ID   string `path:"id" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"The module, such as meals"`
	Body wire.ModuleSettings
}

func (s *Server) updateModuleSettings(
	ctx context.Context, in *updateModuleSettingsInput,
) (*moduleSettingsOutput, error) {
	m, ok := s.mods.Find(in.ID)
	if !ok {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	if len(in.Body.Settings) > maxModuleSettings {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("the settings are too long"))
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(in.Body.Settings, &object); err != nil || object == nil {
		return nil, kit.Fail(ctx, s.log, kit.Invalid("settings must be a JSON object"))
	}
	next, err := s.keepPhoneSwitches(ctx, m.ID, object, in.Body.Settings)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := s.db.ModuleSettingsSet(ctx, m.ID, next); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	settings, err := s.db.ModuleSettings(ctx, m.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &moduleSettingsOutput{Body: wire.ModuleSettings{Settings: settings}}, nil
}

// phoneKey is the settings key of home.PushSettings.
const phoneKey = "phone"

// keepPhoneSwitches is the settings to store: what was sent, with the stored
// phone switches when it says nothing of them. A module's own form does not
// know them, and saving it must not send to phones again what a parent
// switched off.
func (s *Server) keepPhoneSwitches(
	ctx context.Context, module string, sent map[string]json.RawMessage, raw json.RawMessage,
) (json.RawMessage, error) {
	if _, says := sent[phoneKey]; says {
		return raw, nil
	}
	if !slices.ContainsFunc(s.home.Src.PushLines, func(l home.PushLine) bool { return l.Module == module }) {
		return raw, nil
	}
	stored, err := s.db.ModuleSettings(ctx, module)
	if err != nil {
		return nil, err
	}
	var kept map[string]json.RawMessage
	if len(stored) > 0 {
		if err := json.Unmarshal(stored, &kept); err != nil {
			return nil, fmt.Errorf("httpapi: stored module settings: %w", err)
		}
	}
	if kept[phoneKey] == nil {
		return raw, nil
	}
	sent[phoneKey] = kept[phoneKey]
	next, err := json.Marshal(sent)
	if err != nil {
		return nil, fmt.Errorf("httpapi: module settings: %w", err)
	}
	return next, nil
}
