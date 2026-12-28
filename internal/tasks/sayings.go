package tasks

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the add endpoint's schema holds a body to, which a typed sentence is
// held to as well: Talk's Add does not go through the endpoint's validation.
const (
	titleLength = 120
	noteLength  = 500
)

var (
	_ home.Sayable = (*Service)(nil)

	titleLong = fmt.Sprintf("Keep the title to %d letters or fewer.", titleLength)
	noteLong  = fmt.Sprintf("Keep the note to %d letters or fewer.", noteLength)
)

// Why taking back a repeating to-do's tick is refused: the next one it made
// is done, or has changed since it was made, and is kept.
const (
	sayNextTicked  = "Take back the tick on the next one first."
	sayNextChanged = "The next one has been changed. Remove it first."
)

// Sayings is the to-do Talk may add from a typed sentence. It tells what the
// add endpoint tells, and Add does what the endpoint does (create).
func (s *Service) Sayings() []home.Saying {
	return []home.Saying{{
		Kind:   "todo",
		Event:  "tasks.added",
		Topics: []string{ID, "todos", "people"},
		Add:    s.say,
	}}
}

// say adds a to-do from text fields: title, personId (left out, the person
// signed in), due (YYYY-MM-DD) and note. It answers "Title for Name".
func (s *Service) say(ctx context.Context, fields map[string]string) (string, error) {
	b, err := bodyOf(ctx, fields)
	if err != nil {
		return "", err
	}
	made, err := s.create(ctx, &b)
	if err != nil {
		return "", err
	}
	person, err := kit.ActivePerson(ctx, s.deps.DB, made.PersonID)
	if err != nil {
		return "", fmt.Errorf("tasks: say: %w", err)
	}
	return made.Title + " for " + person.Name, nil
}

// bodyOf reads the endpoint's body out of text, refusing what the endpoint's
// schema refuses.
func bodyOf(ctx context.Context, fields map[string]string) (wire.TaskInput, error) {
	b := wire.TaskInput{Title: fields["title"], Note: fields["note"]}
	if utf8.RuneCountInString(b.Title) > titleLength {
		return b, kit.Invalid(titleLong)
	}
	if utf8.RuneCountInString(b.Note) > noteLength {
		return b, kit.Invalid(noteLong)
	}
	if strings.TrimSpace(b.Title) == "" {
		return b, kit.Invalid(needTitle)
	}
	who := strings.TrimSpace(fields["personId"])
	if who == "" {
		b.PersonID = auth.From(ctx).PersonID
	} else if id, err := strconv.ParseInt(who, 10, 64); err == nil {
		b.PersonID = id
	}
	if b.PersonID < 1 {
		return b, kit.Invalid(whoSentence)
	}
	if due := strings.TrimSpace(fields["due"]); due != "" {
		b.Due = &due
	}
	return b, nil
}
