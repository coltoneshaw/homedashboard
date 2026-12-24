package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxExport is the most lines one export holds.
const maxExport = 10000

// registerLogs wires the log of what the dashboard did. Entries are written
// with kit.Record: by the server for every change made through the API, by
// the platform for every read of an outside system, and by any module.
func (s *Server) registerLogs(api huma.API) {
	huma.Register(api, kit.Op("list-logs", http.MethodGet, "/logs", "What the dashboard did", "Logs",
		auth.CapParent,
		kit.Describe("Newest first. Each entry has a level, a code when it did not work, the module and the caller "+
			"inside it, who did it and from where, the error, and the calls it made. Debug entries (it worked and "+
			"nothing came of it) are left out unless level names debug. Two weeks are kept.")),
		s.listLogs)
	export := kit.Op("export-logs", http.MethodGet, "/logs/export", "The log as JSON Lines", "Logs",
		auth.CapParent,
		kit.Describe("The same entries, narrowed the same way, as a file: one JSON object a line, oldest first, "+
			"each the same record GET /logs answers with."))
	// A file, not a JSON answer: it is followed as a link, not called.
	export.Responses = map[string]*huma.Response{"200": {
		Description: "The log, one entry a line",
		Content:     map[string]*huma.MediaType{"application/x-ndjson": {Schema: &huma.Schema{Type: "string"}}},
	}}
	huma.Register(api, export, s.exportLogs)
}

// The two inputs name the same filters: huma reads a parameter only from
// the input's own fields.
type listLogsInput struct {
	Levels  []string `query:"level" enum:"debug,info,warn,error" doc:"The levels to include, with commas between. Left out, everything but debug."`
	Code    string   `query:"code" pattern:"^[a-z][a-z_]{0,39}$" doc:"Only what did not work for this reason."`
	Source  string   `query:"source" enum:"api,sync,service" doc:"Only requests, reads of outside systems, or modules' own work."`
	Module  string   `query:"module" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"Only this module's."`
	Kind    string   `query:"kind" pattern:"^[a-z][a-z0-9_-]{0,59}$" doc:"Only this caller inside the module."`
	Subject string   `query:"subject" maxLength:"120" doc:"Only about this: an integration's key."`
	Search  string   `query:"q" maxLength:"80" doc:"Words to find in what an entry says, or a request's id."`
	Limit   int      `query:"limit" minimum:"1" maximum:"500" default:"100" doc:"The most to return."`
}

type exportLogsInput struct {
	Levels  []string `query:"level" enum:"debug,info,warn,error" doc:"The levels to include, with commas between. Left out, everything but debug."`
	Code    string   `query:"code" pattern:"^[a-z][a-z_]{0,39}$" doc:"Only what did not work for this reason."`
	Source  string   `query:"source" enum:"api,sync,service" doc:"Only requests, reads of outside systems, or modules' own work."`
	Module  string   `query:"module" pattern:"^[a-z][a-z0-9]{0,29}$" doc:"Only this module's."`
	Kind    string   `query:"kind" pattern:"^[a-z][a-z0-9_-]{0,59}$" doc:"Only this caller inside the module."`
	Subject string   `query:"subject" maxLength:"120" doc:"Only about this: an integration's key."`
	Search  string   `query:"q" maxLength:"80" doc:"Words to find in what an entry says, or a request's id."`
}

type logsOutput struct {
	Body wire.LogList
}

func (s *Server) listLogs(ctx context.Context, in *listLogsInput) (*logsOutput, error) {
	// One more than asked for says whether there are older ones.
	entries, err := s.db.LogEntries(ctx, store.LogFilter{
		Module: in.Module, Kind: in.Kind, Subject: in.Subject, Source: in.Source, Levels: in.Levels, Code: in.Code,
		Search: in.Search, Limit: in.Limit + 1,
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := &logsOutput{Body: wire.LogList{Codes: kit.Codes()}}
	if len(entries) > in.Limit {
		entries, out.Body.HasMore = entries[:in.Limit], true
	}
	if out.Body.Entries, err = s.toWireLogs(ctx, entries); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return out, nil
}

// toWireLogs turns entries into the record the screen and the export share,
// naming each one's module and whoever did it. The log is the parents' record
// of who did what, so a person who has since been made inactive is still
// named on what they did: the rule that keeps an inactive person off a read
// is for screens that offer or show someone as current, and this is not one.
func (s *Server) toWireLogs(ctx context.Context, entries []store.LogEntry) ([]wire.LogEntry, error) {
	people, err := s.db.PeopleList(ctx, false)
	if err != nil {
		return nil, err
	}
	devices, err := s.db.DeviceList(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(people))
	for i := range people {
		names[people[i].ID] = people[i].Name
	}
	screens := make(map[int64]string, len(devices))
	for i := range devices {
		screens[devices[i].ID] = devices[i].Name
	}
	out := make([]wire.LogEntry, 0, len(entries))
	for i := range entries {
		e := &entries[i]
		entry := wire.LogEntry{
			ID: e.ID, Time: e.StartedAt, Level: e.Level, Message: e.Title, Code: e.Code, Error: e.Error, Detail: e.Detail,
			Source: e.Source, Module: e.Module, ModuleName: e.Module, Kind: e.Kind, Caller: kit.Caller(e.Module, e.Kind),
			Subject: e.Subject, PersonID: e.PersonID, IP: e.IP, RequestID: e.RequestID, DurationMs: e.TookMs,
			Actor:  wire.LogActor{Kind: e.Actor, PersonID: e.ActorPersonID, DeviceID: e.ActorDeviceID},
			Fields: make(map[string]string, len(e.Facts)), Calls: make([]wire.LogCall, 0, len(e.Steps)),
			Changes: make([]wire.LogChange, 0, len(e.Changes)),
		}
		if m, ok := s.mods.Find(e.Module); ok {
			entry.ModuleName = m.Name
		} else if e.Module == platformModule {
			// The platform is where everything is; its callers need no prefix.
			entry.ModuleName, entry.Caller = "Platform", e.Kind
		}
		switch {
		case e.ActorPersonID != nil:
			entry.Actor.Name = names[*e.ActorPersonID]
		case e.ActorDeviceID != nil:
			entry.Actor.Name = screens[*e.ActorDeviceID]
		}
		for _, fact := range e.Facts {
			switch {
			case e.Source != kit.SourceAPI:
				entry.Fields[fact.Label] = fact.Value
			case fact.Label == "method":
				entry.Method = fact.Value
			case fact.Label == "path":
				entry.Path = fact.Value
			case fact.Label == "status":
				// Written by the server as a number; one that is not reads as 0.
				entry.Status, _ = strconv.Atoi(fact.Value)
			default:
				entry.Fields[fact.Label] = fact.Value
			}
		}
		for _, step := range e.Steps {
			entry.Calls = append(entry.Calls, wire.LogCall{
				Request: step.Label, Status: step.Result, IsOK: step.IsOK, DurationMs: step.TookMs, Note: step.Note,
			})
		}
		for _, c := range e.Changes {
			entry.Changes = append(entry.Changes, wire.LogChange{Did: c.Did, What: c.What, Name: c.Name, In: c.In, How: c.How})
		}
		out = append(out, entry)
	}
	return out, nil
}

type exportLogsOutput struct {
	ContentType string `header:"Content-Type"`
	Disposition string `header:"Content-Disposition"`
	Body        []byte
}

func (s *Server) exportLogs(ctx context.Context, in *exportLogsInput) (*exportLogsOutput, error) {
	found, err := s.db.LogEntries(ctx, store.LogFilter{
		Module: in.Module, Kind: in.Kind, Subject: in.Subject, Source: in.Source, Levels: in.Levels, Code: in.Code,
		Search: in.Search, Limit: maxExport,
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	entries, err := s.toWireLogs(ctx, found)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	var file bytes.Buffer
	lines := json.NewEncoder(&file)
	// A log file reads oldest first.
	for i := len(entries) - 1; i >= 0; i-- {
		if err := lines.Encode(&entries[i]); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	name := "homedashboard-logs-" + s.home.Clock.Now().UTC().Format("20060102-150405") + ".jsonl"
	return &exportLogsOutput{
		ContentType: "application/x-ndjson", Disposition: `attachment; filename="` + name + `"`, Body: file.Bytes(),
	}, nil
}
