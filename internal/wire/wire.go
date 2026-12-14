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
//
// Enums: a field that takes one of a fixed set of words is a Go string with
// two tags, huma's `enum:"a,b"` (validation and the OpenAPI document) and
// tygo's `tstype:"'a' | 'b'"` (the TypeScript union). Proved on Health.Status
// with tygo v0.2.21: wire.ts carries `status: 'ok' | 'degraded'`, huma ignores
// the tag it does not know, and `omitempty` still yields an optional field
// (`role?: 'parent' | 'kid'`). The two tags are written by hand and must list
// the same words; TestEnumTagsAgree checks that they do. There are no exported
// const groups here: an unused one fails the frontend's dead-code check.
//
// Conventions: JSON is camelCase. IDs are int64. Dates are strings in
// YYYY-MM-DD with `format:"date"`. Times of day are strings matching
// HH:MM. Timestamps are time.Time. Optional fields are pointers with
// omitempty. Lists sit inside an envelope struct and are never null.
//
// One file per area: this one, system.go, session.go, people.go, devices.go
// and shared.go are Foundation's; each feature adds its own.
package wire
