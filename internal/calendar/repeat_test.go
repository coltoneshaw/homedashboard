package calendar

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A write's rule comes from Repeat or the old words; the two together must
// agree, and the old words alone write the rule they always did.
func TestRuleAsked(t *testing.T) {
	t.Parallel()
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.December, 14, 9, 0, 0, 0, chicago)
	week := &wire.Repeat{Every: "week", Interval: 1}
	fortnight := &wire.Repeat{Every: "week", Interval: 2, Weekdays: 1}
	counted := &wire.Repeat{Every: "month", Interval: 1, Count: 12}
	tests := []struct {
		name    string
		repeat  *wire.Repeat
		repeats string
		count   int
		rrule   string
		refused bool
		clear   bool
	}{
		{"nothing", nil, "", 0, "", false, false},
		{"never", nil, "never", 0, "", false, false},
		{"the old words", nil, "weekly", 2, "RRULE:FREQ=WEEKLY;COUNT=2", false, false},
		{"a count with no words is ignored", nil, "", 5, "", false, false},
		{"a rule alone", fortnight, "", 0, "RRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=MO", false, false},
		{"a plain rule and its word", week, "weekly", 0, "RRULE:FREQ=WEEKLY", false, false},
		{"a counted rule, its word and count", counted, "monthly", 12, "RRULE:FREQ=MONTHLY;COUNT=12", false, false},
		{"another word", week, "daily", 0, "", true, false},
		{"never beside a rule", week, "never", 0, "", true, false},
		{"another count", counted, "monthly", 6, "", true, false},
		{"a word beside a rule it cannot say", fortnight, "weekly", 0, "", true, false},
		{"a rule Valid refuses", &wire.Repeat{Every: "day", Interval: 1, Weekdays: 1}, "", 0, "", true, false},
		{"clear alone", nil, "", 0, "", false, true},
		{"clear beside never", nil, "never", 0, "", false, true},
		{"clear beside a rule", week, "", 0, "", true, true},
		{"clear beside a word", nil, "weekly", 0, "", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := wire.CalendarEventInput{Start: start, End: start.Add(time.Hour), Repeat: tt.repeat, Repeats: tt.repeats, RepeatCount: tt.count, ClearRepeat: tt.clear}
			r, err := ruleAsked(&in, chicago)
			if (err != nil) != tt.refused {
				t.Fatalf("err = %v, refused %v", err, tt.refused)
			}
			got := ""
			if r != nil {
				got = rruleOf(r, false, chicago)
			}
			if got != tt.rrule {
				t.Fatalf("rule = %q, want %q", got, tt.rrule)
			}
		})
	}
}

// What Google has is read back when it is inside a Rule's subset, a last
// day written as a time read as its day where the household lives; the old
// words come back only for a rule they can say.
func TestRuleRead(t *testing.T) {
	t.Parallel()
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	until := dates.MustParse("2027-06-30")
	tests := []struct {
		name  string
		rules []string
		want  *repeat.Rule
		word  string
		count int
		first string // the event's first day; empty is Thursday the 14th
		label string
	}{
		{"plain weekly", []string{"RRULE:FREQ=WEEKLY"}, &repeat.Rule{Every: repeat.Week, Interval: 1}, "weekly", 0, "", "Every week on Thu"},
		{"plain monthly", []string{"RRULE:FREQ=MONTHLY"}, &repeat.Rule{Every: repeat.Month, Interval: 1}, "monthly", 0, "", "Monthly on the 14th"},
		{"every 2 weeks", []string{"RRULE:FREQ=WEEKLY;INTERVAL=2"}, &repeat.Rule{Every: repeat.Week, Interval: 2}, "", 0, "", "Every 2 weeks on Thu"},
		{"every 3 months", []string{"RRULE:FREQ=MONTHLY;INTERVAL=3"}, &repeat.Rule{Every: repeat.Month, Interval: 3}, "", 0, "", "Every 3 months on the 14th"},
		{"plain with a count", []string{"RRULE:FREQ=WEEKLY;COUNT=26"}, &repeat.Rule{Every: repeat.Week, Interval: 1, Count: 26}, "weekly", 26, "", "Every week on Thu, 26 times"},
		{"monthly until a day", []string{"RRULE:FREQ=MONTHLY;UNTIL=20270630"}, &repeat.Rule{Every: repeat.Month, Interval: 1, EndsOn: until}, "", 0, "", "Monthly on the 14th, until Jun 30"},
		{"on the 31st", []string{"RRULE:FREQ=MONTHLY"}, &repeat.Rule{Every: repeat.Month, Interval: 1}, "monthly", 0, "2027-01-31", "Monthly on the 31st"},
		{"its own days", []string{"RRULE:FREQ=WEEKLY;BYDAY=MO,WE"}, &repeat.Rule{Every: repeat.Week, Interval: 1, Weekdays: 1 | 4}, "", 0, "", "Every week on Mon, Wed"},
		{"until a day", []string{"RRULE:FREQ=DAILY;UNTIL=20270630"}, &repeat.Rule{Every: repeat.Day, Interval: 1, EndsOn: until}, "", 0, "", "Every day, until Jun 30"},
		{"until a time", []string{"RRULE:FREQ=DAILY;UNTIL=20270701T045959Z"}, &repeat.Rule{Every: repeat.Day, Interval: 1, EndsOn: until}, "", 0, "", "Every day, until Jun 30"},
		{"the last Friday", []string{"RRULE:FREQ=MONTHLY;BYDAY=-1FR"}, &repeat.Rule{Every: repeat.Month, Interval: 1, Nth: -1, Weekday: 5}, "", 0, "", "Monthly on the last Friday"},
		{"two rules", []string{"RRULE:FREQ=DAILY", "RRULE:FREQ=WEEKLY"}, nil, "", 0, "", ""},
		{"an exception date", []string{"EXDATE:20270101"}, nil, "", 0, "", ""},
		{"hourly", []string{"RRULE:FREQ=HOURLY"}, nil, "", 0, "", ""},
		{"certain months", []string{"RRULE:FREQ=YEARLY;BYMONTH=1,7"}, nil, "", 0, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ruleRead(tt.rules, chicago)
			if (got == nil) != (tt.want == nil) || got != nil && *got != *tt.want {
				t.Fatalf("rule = %+v, want %+v", got, tt.want)
			}
			if word, count := plainOf(got); word != tt.word || count != tt.count {
				t.Fatalf("old words = %q %d, want %q %d", word, count, tt.word, tt.count)
			}
			if got == nil {
				return
			}
			first := dates.MustParse("2027-01-14")
			if tt.first != "" {
				first = dates.MustParse(tt.first)
			}
			if label := labelOf(got, first); label != tt.label {
				t.Fatalf("label = %q, want %q", label, tt.label)
			}
		})
	}
}
