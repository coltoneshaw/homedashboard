package tasks

import (
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// What a to-do says in its person's log. Each entry is about the person's
// to-dos (personThing), so a reader who may not see them is not sent it.

// givenLine is a to-do made for a person or moved to them: given when
// somebody else made it, added when they made it themselves.
func givenLine(t *task) kit.LogLine {
	kind, title := "given", "Given: "+t.Title
	if t.CreatedBy != nil && *t.CreatedBy == t.PersonID {
		kind, title = "added", "Added: "+t.Title
	}
	if t.DueOn != nil {
		title += ", due " + t.DueOn.WithWeekday()
	}
	return line(t, kind, title)
}

// tickLine is a to-do ticked or the tick taken back.
func tickLine(t *task, done bool) kit.LogLine {
	if done {
		return line(t, "done", "Done: "+t.Title)
	}
	return line(t, "undone", "Taken back: "+t.Title)
}

// removedLine is a to-do taken off the list. It has no link: the to-do is
// gone, so there is nothing to open.
func removedLine(t *task) kit.LogLine {
	return kit.LogLine{
		PersonID: t.PersonID, Kind: "removed", Title: "Removed: " + t.Title, Thing: personThing(t.PersonID),
	}
}

func line(t *task, kind, title string) kit.LogLine {
	return kit.LogLine{
		PersonID: t.PersonID, Kind: kind, Title: title, Thing: personThing(t.PersonID),
		Link: &kit.LogLink{Module: ID, Key: strconv.FormatInt(t.ID, 10)},
	}
}
