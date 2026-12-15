package dates

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()
	d, err := Parse("2026-12-14")
	if err != nil {
		t.Fatal(err)
	}
	if d != (Date{Year: 2026, Month: time.December, Day: 14}) || d.String() != "2026-12-14" {
		t.Fatalf("round trip: %+v %s", d, d)
	}
	for _, bad := range []string{"", "2026-13-01", "2026-02-30", "14/12/2026", "2026-12-14T10:00:00Z"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) should fail", bad)
		}
	}
	if !(Date{}).IsZero() || d.IsZero() {
		t.Error("IsZero is wrong")
	}
}

func TestWeekAndMonthEdges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		day      string
		weekday  int
		monday   string
		monthEnd string
	}{
		{"2026-12-14", 1, "2026-12-14", "2026-12-31"}, // a Monday
		{"2026-12-13", 7, "2026-12-07", "2026-12-31"}, // the Sunday before
		{"2027-01-01", 5, "2026-12-28", "2027-01-31"}, // a week across the new year
		{"2028-02-29", 2, "2028-02-28", "2028-02-29"}, // leap day
		{"2027-02-10", 3, "2027-02-08", "2027-02-28"},
	}
	for _, tc := range cases {
		d := MustParse(tc.day)
		if d.Weekday() != tc.weekday {
			t.Errorf("%s weekday = %d, want %d", tc.day, d.Weekday(), tc.weekday)
		}
		if got := d.Monday().String(); got != tc.monday {
			t.Errorf("%s Monday = %s, want %s", tc.day, got, tc.monday)
		}
		if got := d.MonthEnd().String(); got != tc.monthEnd {
			t.Errorf("%s MonthEnd = %s, want %s", tc.day, got, tc.monthEnd)
		}
		if d.MonthStart().Day != 1 || d.MonthStart().Month != d.Month {
			t.Errorf("%s MonthStart = %s", tc.day, d.MonthStart())
		}
	}
}

func TestArithmetic(t *testing.T) {
	t.Parallel()
	d := MustParse("2026-12-30")
	if got := d.AddDays(3).String(); got != "2027-01-02" {
		t.Errorf("AddDays across the year: %s", got)
	}
	if got := d.AddDays(-30).String(); got != "2026-11-30" {
		t.Errorf("AddDays back: %s", got)
	}
	if got := MustParse("2027-01-31").AddMonths(1).String(); got != "2027-02-01" {
		t.Errorf("AddMonths: %s", got)
	}
	if got := MustParse("2026-12-25").Sub(MustParse("2026-12-14")); got != 11 {
		t.Errorf("Sub = %d, want 11", got)
	}
	// A week with a clock change is still seven days long.
	if got := MustParse("2027-03-15").Sub(MustParse("2027-03-08")); got != 7 {
		t.Errorf("Sub across a clock change = %d, want 7", got)
	}
	a, b := MustParse("2026-12-14"), MustParse("2026-12-15")
	if !a.Before(b) || !b.After(a) || a.After(b) || a.Compare(a) != 0 {
		t.Error("ordering is wrong")
	}
	if !a.Between(a, b) || b.AddDays(1).Between(a, b) {
		t.Error("Between is wrong")
	}
	if MustParse("2026-02-10").DaysInMonth() != 28 {
		t.Error("February 2026 has 28 days")
	}
}

func TestLocalTimes(t *testing.T) {
	t.Parallel()
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	d := MustParse("2026-12-14")
	at := d.At(chicago, 10, 5)
	if got := at.UTC().Format(time.RFC3339); got != "2026-12-14T16:05:00Z" {
		t.Errorf("At = %s", got)
	}
	// 23:30 in Chicago is already tomorrow in UTC; In must answer the local day.
	late := d.At(chicago, 23, 30)
	if In(late.UTC(), chicago) != d {
		t.Errorf("In gave %s for a late local evening", In(late.UTC(), chicago))
	}
	if Of(late.UTC()) == d {
		t.Error("Of should use the time's own location")
	}
	if got := d.Start(chicago); got.Hour() != 0 || In(got, chicago) != d {
		t.Errorf("Start = %s", got)
	}
	if got := d.AtTime(chicago, TimeOfDay{Hour: 18}); !got.Equal(d.At(chicago, 18, 0)) {
		t.Errorf("AtTime = %s", got)
	}
}

func TestTimeOfDay(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, label, spoken string
		minutes           int
	}{
		{"18:00", "6:00", "6 pm", 1080},
		{"09:00", "9:00", "9 am", 540},
		{"00:15", "12:15", "12:15 am", 15},
		{"12:30", "12:30", "12:30 pm", 750},
		{"17:30", "5:30", "5:30 pm", 1050},
	}
	for _, tc := range cases {
		tod, err := ParseTimeOfDay(tc.in)
		if err != nil {
			t.Fatal(err)
		}
		if tod.String() != tc.in || tod.Label() != tc.label || tod.Spoken() != tc.spoken || tod.Minutes() != tc.minutes {
			t.Errorf("%s: got %s / %s / %s / %d", tc.in, tod, tod.Label(), tod.Spoken(), tod.Minutes())
		}
	}
	for _, bad := range []string{"", "6:00", "24:00", "12:60", "12-30", "ab:cd"} {
		if _, err := ParseTimeOfDay(bad); err == nil {
			t.Errorf("ParseTimeOfDay(%q) should fail", bad)
		}
	}
}

func TestLabels(t *testing.T) {
	t.Parallel()
	d := MustParse("2026-12-13")
	if d.Long() != "Sunday, December 13" || d.Short() != "Dec 13" {
		t.Errorf("Long %q, Short %q", d.Long(), d.Short())
	}
	if d.WeekdayName() != "Sunday" || d.WeekdayShort() != "Sun" || d.MonthName() != "December" || d.MonthShort() != "Dec" {
		t.Error("names are wrong")
	}
	ranges := []struct{ from, to, want string }{
		{"2027-04-24", "2027-04-24", "Apr 24"},
		{"2027-07-08", "2027-07-12", "Jul 8 to 12"},
		{"2027-08-28", "2027-09-06", "Aug 28 to Sep 6"},
	}
	for _, tc := range ranges {
		if got := RangeLabel(MustParse(tc.from), MustParse(tc.to)); got != tc.want {
			t.Errorf("RangeLabel(%s, %s) = %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
	if got := RangeLabel(MustParse("2027-04-24"), Date{}); got != "Apr 24" {
		t.Errorf("RangeLabel with no end = %q", got)
	}
	if got := WeekdayRange(MustParse("2026-12-16"), MustParse("2026-12-17")); got != "Wednesday to Thursday" {
		t.Errorf("WeekdayRange = %q", got)
	}
	if got := WeekdayRange(d, d); got != "Sunday" {
		t.Errorf("WeekdayRange of one day = %q", got)
	}
	if ISOWeekdayName(1) != "Monday" || ISOWeekdayName(7) != "Sunday" || ISOWeekdayName(0) != "" {
		t.Error("ISOWeekdayName is wrong")
	}
	if Sleeps(1) != "1 sleep" || Sleeps(11) != "11 sleeps" || Count(0, "week", "weeks") != "0 weeks" {
		t.Error("counts are wrong")
	}
	from := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	if got := ClockRange(from, from.Add(7*time.Hour)); got != "8:00 to 3:00" {
		t.Errorf("ClockRange = %q", got)
	}
}

func TestDateIsAStringInJSON(t *testing.T) {
	t.Parallel()
	type payload struct {
		On Date `json:"on"`
	}
	b, err := json.Marshal(payload{On: MustParse("2026-12-25")})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"on":"2026-12-25"}` {
		t.Fatalf("marshalled as %s", b)
	}
	var back payload
	if err := json.Unmarshal(b, &back); err != nil || back.On != MustParse("2026-12-25") {
		t.Fatalf("unmarshal: %v %+v", err, back)
	}
	if err := json.Unmarshal([]byte(`{"on":"soon"}`), &back); err == nil {
		t.Fatal("a bad date should not unmarshal")
	}
}
