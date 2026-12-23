package kit

import (
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// IDPath is the input of an operation whose only parameter is an {id} in the
// path: use *kit.IDPath as the handler's input type.
//
// An input that also has a Body declares its own ID field with the same
// tags: huma reads path parameters from the input struct's own fields.
type IDPath struct {
	ID int64 `path:"id" minimum:"1" doc:"The id of the thing."`
}

// Ptr returns a pointer to v, for an optional wire field.
func Ptr[T any](v T) *T { return &v }

// ParseDate reads a YYYY-MM-DD wire date, answering 422 when it is not one.
// field is the name the caller sent it under, for the sentence.
func ParseDate(field, value string) (dates.Date, error) {
	d, err := dates.Parse(value)
	if err != nil {
		return dates.Date{}, huma.Error422UnprocessableEntity(field + " must be a date, as YYYY-MM-DD")
	}
	return d, nil
}

// Date writes a date for the wire.
func Date(d dates.Date) string { return d.String() }

// DatePtr writes an optional date for the wire.
func DatePtr(d *dates.Date) *string {
	if d == nil {
		return nil
	}
	return Ptr(d.String())
}

// Name is a name as the person typed it, trimmed, or a 422 when nothing is
// left of it.
func Name(s string) (string, error) {
	name := strings.TrimSpace(s)
	if name == "" {
		return "", Invalid("name cannot be blank")
	}
	return name, nil
}

// maxRangeDays is the longest stretch a list answers for: a year and a
// month, which is every calendar view and no accident.
const maxRangeDays = 400

// DayRange is the two query parameters every list by date takes. Embed it
// in the operation's input and call Dates.
type DayRange struct {
	From string `query:"from" doc:"The first day, as YYYY-MM-DD. Left out, today." example:"2026-12-14"`
	To   string `query:"to" doc:"The last day, included. Left out, the same day as from." example:"2026-12-20"`
}

// Dates reads the range. A missing from is today, and a missing to is from,
// so no parameters at all is today alone. It answers 422 for a day that is
// not one, a range that ends before it starts, and one longer than a year
// and a month.
func (r DayRange) Dates(today dates.Date) (from, to dates.Date, err error) {
	from = today
	if r.From != "" {
		if from, err = ParseDate("from", r.From); err != nil {
			return dates.Date{}, dates.Date{}, err
		}
	}
	to = from
	if r.To != "" {
		if to, err = ParseDate("to", r.To); err != nil {
			return dates.Date{}, dates.Date{}, err
		}
	}
	if to.Before(from) {
		return dates.Date{}, dates.Date{}, huma.Error422UnprocessableEntity("to is before from")
	}
	if to.Sub(from) > maxRangeDays {
		return dates.Date{}, dates.Date{}, huma.Error422UnprocessableEntity("that is too many days to ask for at once")
	}
	return from, to, nil
}

// ForPerson is the query parameter of a list that can be narrowed to one
// person. Embed it in the operation's input.
type ForPerson struct {
	PersonID int64 `query:"personId" minimum:"1" doc:"Only this person's. Left out, everyone's."`
}

// Person is the person asked for, and whether one was.
func (p ForPerson) Person() (int64, bool) { return p.PersonID, p.PersonID != 0 }

// TickDate applies the rule for which day a tick may be for. Anyone may tick
// for today. A parent may also tick for an earlier day. Nobody may tick for a
// day that has not come: completions are unique per period, so without this
// an enrolled browser could tick the same chore for other weeks and earn a
// star each time. An empty requested is today.
func TickDate(requested string, today dates.Date, by auth.Principal) (dates.Date, error) {
	if requested == "" {
		return today, nil
	}
	date, err := ParseDate("date", requested)
	if err != nil {
		return dates.Date{}, err
	}
	switch {
	case date == today:
		return date, nil
	case date.After(today):
		return dates.Date{}, Invalid("date cannot be after today")
	case !by.Parent():
		return dates.Date{}, Invalid("Only a parent can tick for another day.")
	default:
		return date, nil
	}
}
