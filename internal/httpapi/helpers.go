package httpapi

import (
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// noDeadline clears a connection deadline.
var noDeadline time.Time

// idPath is the input of an operation whose only parameter is an {id} in the
// path: use *idPath as the handler's input type.
//
// Do not embed it in an input that also has a Body. huma skips an embedded
// field whose type is unexported, so the id would silently be zero; such an
// input declares its own ID field with the same tags.
type idPath struct {
	ID int64 `path:"id" minimum:"1" doc:"The id of the thing."`
}

// ptr returns a pointer to v, for optional wire fields.
func ptr[T any](v T) *T { return &v }

// parseDate reads a YYYY-MM-DD wire date, answering 422 when it is not one.
func parseDate(field, value string) (dates.Date, error) {
	d, err := dates.Parse(value)
	if err != nil {
		return dates.Date{}, huma.Error422UnprocessableEntity(field + " must be a date, as YYYY-MM-DD")
	}
	return d, nil
}

// fmtDate writes a date for the wire.
func fmtDate(d dates.Date) string { return d.String() }

// fmtDatePtr writes an optional date for the wire.
func fmtDatePtr(d *dates.Date) *string {
	if d == nil {
		return nil
	}
	return ptr(d.String())
}
