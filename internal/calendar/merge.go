package calendar

import (
	"slices"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// sameKey is what makes two events the same: their title as the wall sees
// it (capitals and extra spaces do not count), and their start, end and
// all-day alike. A calendar that shows only its times has the title "Busy",
// so it merges only with another event the wall also sees as "Busy".
type sameKey struct {
	title      string
	start, end int64
	allDay     bool
}

func keyOf(e *home.Event) sameKey {
	return sameKey{
		title: strings.ToLower(strings.Join(strings.Fields(e.Title), " ")),
		start: e.Start.UnixNano(), end: e.End.UnixNano(), allDay: e.AllDay,
	}
}

// mergeSame folds the events of several calendars that are the same event
// into one, owned by all their people. The merged event keeps the identity
// of the first editable copy, else the first. Events with no calendar (dates
// other features contribute) are left alone, and so are two copies on one
// calendar.
func mergeSame(in []home.Event) []home.Event {
	out := make([]home.Event, 0, len(in))
	at := map[sameKey]int{}
	for i := range in {
		e := in[i]
		if len(e.Sources) == 0 {
			out = append(out, e)
			continue
		}
		k := keyOf(&e)
		j, ok := at[k]
		if !ok || slices.ContainsFunc(out[j].Sources, func(f home.EventFeed) bool { return f.FeedID == e.Sources[0].FeedID }) {
			at[k] = len(out)
			e.Sources = slices.Clone(e.Sources)
			e.PersonIDs = slices.Clone(e.PersonIDs)
			out = append(out, e)
			continue
		}
		m := &out[j]
		if !m.Editable && e.Editable {
			m.ID, m.EntryID, m.Editable, m.Repeating = e.ID, e.EntryID, e.Editable, e.Repeating
		}
		m.Sources = append(m.Sources, e.Sources...)
		for _, p := range e.PersonIDs {
			if !slices.Contains(m.PersonIDs, p) {
				m.PersonIDs = append(m.PersonIDs, p)
			}
		}
		m.Family = m.Family || e.Family
		if e.Masked {
			m.Masked = true
		}
		if e.Health {
			m.Health = true
		}
		if m.Masked {
			m.Title = "Busy"
		}
		if m.Masked || m.Health {
			m.Location = ""
		}
		if m.Health && !m.Masked {
			m.Title = "Appointment"
		}
	}
	for i := range out {
		slices.SortStableFunc(out[i].Sources, func(a, b home.EventFeed) int {
			if a.PersonID != b.PersonID {
				return int(a.PersonID - b.PersonID)
			}
			return int(a.FeedID - b.FeedID)
		})
	}
	return out
}

// mergedHolding is the merged event that has the stored entry among its
// sources, or nil.
func mergedHolding(merged []home.Event, entryID int64) *home.Event {
	for i := range merged {
		if slices.ContainsFunc(merged[i].Sources, func(f home.EventFeed) bool { return f.EntryID == entryID }) {
			return &merged[i]
		}
	}
	return nil
}
