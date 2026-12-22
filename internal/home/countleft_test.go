package home_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

func TestCountLeft(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		todo home.Todo
		want int
	}{
		{"open and due today", home.Todo{PersonID: 1, Due: home.DueToday}, 1},
		{"open and late", home.Todo{PersonID: 1, Due: home.DueLate}, 1},
		{"done and late", home.Todo{PersonID: 1, Due: home.DueLate, Done: true}, 0},
		{"open for later", home.Todo{PersonID: 1, Due: home.DueLater}, 0},
		{"open this month", home.Todo{PersonID: 1, Due: home.DueMonth}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := home.CountLeft([]home.Todo{tt.todo})[1]; got != tt.want {
				t.Fatalf("left = %d, want %d", got, tt.want)
			}
		})
	}
}
