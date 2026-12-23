package home_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestGroupTodos(t *testing.T) {
	t.Parallel()
	today := dates.MustParse("2026-12-14")
	soon, far := today.AddDays(3), today.AddDays(40)
	one := int64(1)
	tests := []struct {
		name    string
		todos   []home.Todo
		notices []store.Notice
		// want is the person's overdue, today, notices, coming up and left.
		overdue, now, notes, coming, left int
	}{
		{"nothing", nil, nil, 0, 0, 0, 0, 0},
		{"overdue", []home.Todo{{PersonID: 1, Due: home.DueLate}}, nil, 1, 0, 0, 0, 1},
		{"today", []home.Todo{{PersonID: 1, Due: home.DueToday}}, nil, 0, 1, 0, 0, 1},
		{"done is in no group", []home.Todo{{PersonID: 1, Due: home.DueToday, Done: true}, {PersonID: 1, Due: home.DueLater, Done: true}}, nil, 0, 0, 0, 0, 0},
		{"later is coming up, not counted", []home.Todo{{PersonID: 1, Due: home.DueLater, DueOn: &soon}}, nil, 0, 0, 0, 1, 0},
		{"a month job with no day is coming up", []home.Todo{{PersonID: 1, Due: home.DueMonth}}, nil, 0, 0, 0, 1, 0},
		{"too far ahead is left out", []home.Todo{{PersonID: 1, Due: home.DueLater, DueOn: &far}}, nil, 0, 0, 0, 0, 0},
		{"someone else's", []home.Todo{{PersonID: 2, Due: home.DueToday}}, nil, 0, 0, 0, 0, 0},
		{
			"a notice counts by its count", nil,
			[]store.Notice{{PersonID: &one, Count: 3, Audience: store.AudienceEveryone}},
			0, 0, 1, 0, 3,
		},
		{
			"a parents-only notice never counts", nil,
			[]store.Notice{{PersonID: &one, Count: 3, Audience: store.AudienceParents}},
			0, 0, 0, 0, 0,
		},
		{"a family notice is no one's", nil, []store.Notice{{Count: 2, Audience: store.AudienceEveryone}}, 0, 0, 0, 0, 0},
		{
			"all together",
			[]home.Todo{{PersonID: 1, Due: home.DueLate}, {PersonID: 1, Due: home.DueToday}, {PersonID: 1, Due: home.DueToday}},
			[]store.Notice{{PersonID: &one, Count: 2, Audience: store.AudienceEveryone}},
			1, 2, 1, 0, 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			l := home.GroupTodos(tt.todos, tt.notices, today)[1]
			if l == nil {
				l = &home.TodoLists{}
			}
			got := [5]int{len(l.Overdue), len(l.Today), len(l.Notices), len(l.ComingUp), l.Left}
			want := [5]int{tt.overdue, tt.now, tt.notes, tt.coming, tt.left}
			if got != want {
				t.Fatalf("overdue, today, notices, coming up, left = %v, want %v", got, want)
			}
		})
	}
}
