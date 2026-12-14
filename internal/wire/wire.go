// Package wire holds the JSON shapes that cross the HTTP boundary.
//
// These structs are the contract. huma reads their tags to validate requests
// and to write the OpenAPI document; tygo reads them to generate
// web/src/lib/wire.ts. `make types-check` (in `make check` and CI) fails when
// the generated file is stale, so a field renamed here cannot reach the browser
// with the frontend still asking for the old one.
//
// Only types that cross the wire live here. Store rows and domain types stay
// in their own packages and are converted at the handler.
package wire

import "time"

// Health is the answer from GET /api/v1/health.
type Health struct {
	// Status is "ok" when every dependency answered.
	Status string `json:"status" enum:"ok,degraded"`
	// Version is the build's version string.
	Version string `json:"version"`
	// Database is "ok" or the reason it is not.
	Database string `json:"database"`
}

// Note is one note.
type Note struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}

// NoteList is the answer from GET /api/v1/notes.
type NoteList struct {
	Notes []Note `json:"notes"`
}

// CreateNote is the request body for POST /api/v1/notes. The length bounds
// mirror the CHECK constraint in the notes migration, so huma refuses with a
// 422 that names the field instead of the database refusing with a 500.
type CreateNote struct {
	Body string `json:"body" minLength:"1" maxLength:"2000"`
}
