package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// registerAPI wires every typed JSON endpoint. One place to read the whole API
// surface: method, path, and what each one is for.
func (s *Server) registerAPI(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health", Method: http.MethodGet, Path: "/health",
		Summary: "Service health", Tags: []string{"System"},
		Description: "The build version and whether the database answers. Answers 503 with " +
			"the same body when a dependency is down, so a monitor can read the reason.",
	}, s.getHealth)

	huma.Register(api, huma.Operation{
		OperationID: "list-notes", Method: http.MethodGet, Path: "/notes",
		Summary: "List notes", Tags: []string{"Notes"},
	}, s.listNotes)

	huma.Register(api, huma.Operation{
		OperationID: "create-note", Method: http.MethodPost, Path: "/notes",
		Summary: "Create a note", Tags: []string{"Notes"},
		DefaultStatus: http.StatusCreated,
	}, s.createNote)

	huma.Register(api, huma.Operation{
		OperationID: "delete-note", Method: http.MethodDelete, Path: "/notes/{id}",
		Summary: "Delete a note", Tags: []string{"Notes"},
		DefaultStatus: http.StatusNoContent,
	}, s.deleteNote)
}

type healthOutput struct {
	Status int `json:"-"`
	Body   wire.Health
}

func (s *Server) getHealth(ctx context.Context, _ *struct{}) (*healthOutput, error) {
	out := &healthOutput{
		Status: http.StatusOK,
		Body:   wire.Health{Status: "ok", Version: s.version, Database: "ok"},
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		s.log.Warn("health: database ping failed", "error", err)
		out.Status = http.StatusServiceUnavailable
		out.Body.Status = "degraded"
		out.Body.Database = "unreachable"
	}
	return out, nil
}

type noteListOutput struct {
	Body wire.NoteList
}

func (s *Server) listNotes(ctx context.Context, _ *struct{}) (*noteListOutput, error) {
	notes, err := s.db.ListNotes(ctx)
	if err != nil {
		return nil, s.internal(err)
	}
	out := &noteListOutput{Body: wire.NoteList{Notes: make([]wire.Note, 0, len(notes))}}
	for _, n := range notes {
		out.Body.Notes = append(out.Body.Notes, toWireNote(n))
	}
	return out, nil
}

type createNoteInput struct {
	Body wire.CreateNote
}

type noteOutput struct {
	Body wire.Note
}

func (s *Server) createNote(ctx context.Context, in *createNoteInput) (*noteOutput, error) {
	n, err := s.db.CreateNote(ctx, in.Body.Body)
	if err != nil {
		return nil, s.internal(err)
	}
	return &noteOutput{Body: toWireNote(n)}, nil
}

type deleteNoteInput struct {
	ID int64 `path:"id" minimum:"1"`
}

func (s *Server) deleteNote(ctx context.Context, in *deleteNoteInput) (*struct{}, error) {
	if err := s.db.DeleteNote(ctx, in.ID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("no such note")
		}
		return nil, s.internal(err)
	}
	return &struct{}{}, nil
}

func toWireNote(n store.Note) wire.Note {
	return wire.Note{ID: n.ID, Body: n.Body, CreatedAt: n.CreatedAt}
}

// internal logs the real error and answers a generic 500: a database error
// names tables and constraints, which is detail for the log, not the client.
func (s *Server) internal(err error) error {
	s.log.Error("request failed", "error", err)
	return huma.Error500InternalServerError("internal error")
}
