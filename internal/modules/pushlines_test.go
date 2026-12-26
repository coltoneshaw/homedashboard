package modules_test

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

type tellsPhones struct{ lines []home.PushLine }

func (p tellsPhones) PushLines() []home.PushLine { return p.lines }

// A phone draws a line on a lock screen, so the line is fixed: one that is not
// stops the server at start, naming the module.
func TestALineForPhonesIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		lines []home.PushLine
		want  string
	}{
		{"another module's type", []home.PushLine{{Type: "y.leave", Line: "Time to go"}}, "not its own"},
		{"a type that is only the module", []home.PushLine{{Type: "x.", Line: "Time to go"}}, "not its own"},
		{"no line", []home.PushLine{{Type: "x.leave"}}, "that is not 1 to"},
		{"a space at its end", []home.PushLine{{Type: "x.leave", Line: "Time to go "}}, "that is not 1 to"},
		{"a long line", []home.PushLine{{Type: "x.leave", Line: strings.Repeat("a", 200)}}, "that is not 1 to"},
		{"a number", []home.PushLine{{Type: "x.leave", Line: "Leave in 5"}}, "a digit"},
		{"a place for a value", []home.PushLine{{Type: "x.leave", Line: "Leave for %s"}}, "a digit"},
		{"two lines", []home.PushLine{{Type: "x.leave", Line: "Time\nto go"}}, "a control character"},
		{"one type twice", []home.PushLine{{Type: "x.leave", Line: "Time to go"}, {Type: "x.leave", Line: "Go"}}, "twice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, "modules: x has a push line") || !strings.Contains(got, tc.want) {
					t.Errorf("panic: %q, want it to say %q", got, tc.want)
				}
			}()
			modules.Of(home.Deps{}, []modules.Module{{ID: "x", Name: "X", About: "x", Services: []any{tellsPhones{tc.lines}}}})
			t.Error("the registry was built")
		})
	}
}

// The whole list, over every module. A line here can be read on a locked phone
// by anyone who picks it up: a new row needs a security review.
func TestEveryLineForPhones(t *testing.T) {
	t.Parallel()
	want := map[string]string{"calendar.leave": "Time to leave", "movies.ready": "A film is ready"}
	lines := modules.New(home.Deps{}).Deps().Src.PushLines
	for _, l := range lines {
		if want[l.Type] != l.Line || !strings.HasPrefix(l.Type, l.Module+".") {
			t.Errorf("%s of %s says %q, which this test does not list", l.Type, l.Module, l.Line)
		}
	}
	if len(lines) != len(want) {
		t.Errorf("%d lines, want %d", len(lines), len(want))
	}
}
