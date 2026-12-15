package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerLogs wires the log of what the dashboard did on its own. Entries
// are written with kit.Record, by the platform and by any module.
func (s *Server) registerLogs(api huma.API) {
	huma.Register(api, kit.Op("list-logs", http.MethodGet, "/logs", "What the dashboard did on its own", "Logs",
		auth.CapParent,
		kit.Describe("Newest first: each read of an outside system and anything else a module recorded, with how it went, "+
			"what it brought and the calls it made. Routine entries (it worked and nothing came of it) are left out unless "+
			"asked for. Two weeks are kept.")),
		s.listLogs)
}

type listLogsInput struct {
	Module  string `query:"module" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"Only this module's."`
	Kind    string `query:"kind" pattern:"^[a-z][a-z0-9_]{0,39}$" doc:"Only this kind of thing, in the module's word."`
	Subject string `query:"subject" maxLength:"120" doc:"Only about this: an integration's key."`
	Result  string `query:"result" enum:"ok,failed" doc:"Only what went this way."`
	Routine bool   `query:"routine" doc:"Include what worked and changed nothing."`
	Limit   int    `query:"limit" minimum:"1" maximum:"500" default:"50" doc:"The most to return."`
}

type logsOutput struct {
	Body wire.LogList
}

func (s *Server) listLogs(ctx context.Context, in *listLogsInput) (*logsOutput, error) {
	// One more than asked for says whether there are older ones.
	entries, err := s.db.LogEntries(ctx, store.LogFilter{
		Module: in.Module, Kind: in.Kind, Subject: in.Subject, Result: in.Result, Routine: in.Routine, Limit: in.Limit + 1,
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &logsOutput{Body: wire.LogList{Entries: make([]wire.LogEntry, 0, len(entries))}}
	if len(entries) > in.Limit {
		entries, out.Body.HasMore = entries[:in.Limit], true
	}
	for i := range entries {
		e := &entries[i]
		entry := wire.LogEntry{
			ID: e.ID, Module: e.Module, ModuleName: e.Module, Kind: e.Kind, Subject: e.Subject, Title: e.Title,
			IsOK: e.IsOK, IsQuiet: e.IsQuiet, Detail: e.Detail, PersonID: e.PersonID, StartedAt: e.StartedAt, TookMs: e.TookMs,
			Facts: make([]wire.LogFact, 0, len(e.Facts)), Steps: make([]wire.LogStep, 0, len(e.Steps)),
		}
		if m, ok := s.mods.Find(e.Module); ok {
			entry.ModuleName = m.Name
		}
		for _, fact := range e.Facts {
			entry.Facts = append(entry.Facts, wire.LogFact{Label: fact.Label, Value: fact.Value})
		}
		for _, step := range e.Steps {
			entry.Steps = append(entry.Steps, wire.LogStep{
				Label: step.Label, Result: step.Result, IsOK: step.IsOK, TookMs: step.TookMs, Note: step.Note,
			})
		}
		out.Body.Entries = append(out.Body.Entries, entry)
	}
	return out, nil
}
