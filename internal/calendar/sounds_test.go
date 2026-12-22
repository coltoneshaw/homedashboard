package calendar

import (
	"reflect"
	"testing"
	"time"
)

func TestParseSoundsNeverFailsAndPutsValuesBack(t *testing.T) {
	t.Parallel()
	def := sounds{QuietHours: quietHours{Start: "21:00", End: "07:00"}, Calendars: []feedSound{}}
	for name, tc := range map[string]struct {
		raw  string
		want sounds
	}{
		"nothing stored": {`{}`, def},
		"not an object":  {`[1,2]`, def},
		"wrong types":    {`{"muted":"yes"}`, def},
		"not json":       {`nope`, def},
		"null":           {`null`, def},
		"full": {
			`{"muted":true,"quietHours":{"enabled":true,"start":"22:30","end":"06:15"},"calendars":[{"feedId":3,"chime":true,"minutesBefore":10}]}`,
			sounds{Muted: true, QuietHours: quietHours{Enabled: true, Start: "22:30", End: "06:15"}, Calendars: []feedSound{{3, true, 10}}},
		},
		"bad times fall back": {
			`{"quietHours":{"enabled":true,"start":"25:00","end":"7am"}}`,
			sounds{QuietHours: quietHours{Enabled: true, Start: "21:00", End: "07:00"}, Calendars: []feedSound{}},
		},
		"minutes other than 5 or 10": {
			`{"calendars":[{"feedId":1,"chime":true,"minutesBefore":7},{"feedId":2,"chime":true}]}`,
			sounds{QuietHours: quietHours{Start: "21:00", End: "07:00"}, Calendars: []feedSound{{1, true, 5}, {2, true, 5}}},
		},
		"duplicate and impossible feeds": {
			`{"calendars":[{"feedId":1,"chime":true,"minutesBefore":10},{"feedId":1,"chime":false,"minutesBefore":5},{"feedId":0,"chime":true}]}`,
			sounds{QuietHours: quietHours{Start: "21:00", End: "07:00"}, Calendars: []feedSound{{1, true, 10}}},
		},
	} {
		if got := parseSounds([]byte(tc.raw)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestQuietHoursAcrossMidnight(t *testing.T) {
	t.Parallel()
	at := func(h, m int) time.Time { return time.Date(2026, 12, 14, h, m, 0, 0, time.UTC) }
	night := quietHours{Enabled: true, Start: "21:00", End: "07:00"}
	day := quietHours{Enabled: true, Start: "13:00", End: "15:00"}
	for name, tc := range map[string]struct {
		q    quietHours
		at   time.Time
		want bool
	}{
		"night, before start":       {night, at(20, 59), false},
		"night, at start":           {night, at(21, 0), true},
		"night, before midnight":    {night, at(23, 59), true},
		"night, after midnight":     {night, at(0, 0), true},
		"night, just before end":    {night, at(6, 59), true},
		"night, at end":             {night, at(7, 0), false},
		"night, midday":             {night, at(12, 0), false},
		"same day, inside":          {day, at(14, 0), true},
		"same day, at end":          {day, at(15, 0), false},
		"same day, before":          {day, at(12, 59), false},
		"off":                       {quietHours{Start: "21:00", End: "07:00"}, at(23, 0), false},
		"equal times are no window": {quietHours{Enabled: true, Start: "08:00", End: "08:00"}, at(8, 0), false},
		"unreadable times":          {quietHours{Enabled: true, Start: "x", End: "y"}, at(23, 0), false},
	} {
		if got := tc.q.quietAt(tc.at); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}

func TestMergeListsWallFeedsAndDefaultsToNoChime(t *testing.T) {
	t.Parallel()
	feeds := []feed{
		{ID: 1, Name: "Family", Shows: showsEverything},
		{ID: 2, Name: "School", Shows: showsBusy},
		{ID: 3, Name: "Hidden", Shows: showsHidden},
	}
	s := parseSounds([]byte(`{"calendars":[{"feedId":1,"chime":true,"minutesBefore":10},{"feedId":99,"chime":true,"minutesBefore":5}]}`))
	got := s.merge(feeds, time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC))
	if len(got.Calendars) != 2 {
		t.Fatalf("calendars: %+v, want the two on the wall (the hidden one and the unknown id left out)", got.Calendars)
	}
	if c := got.Calendars[0]; c.FeedID != 1 || !c.Chime || c.MinutesBefore != 10 {
		t.Errorf("family: %+v", c)
	}
	if c := got.Calendars[1]; c.FeedID != 2 || c.Chime || c.MinutesBefore != 5 {
		t.Errorf("school has no entry, so it does not chime: %+v", c)
	}
}
