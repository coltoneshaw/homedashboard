package example_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
)

// The example says one kind, "plant", and tells what its own watering
// endpoint tells, so Talk publishes the same event. An empty or over-long
// name is refused before anything is touched.
func TestTheExampleSaysAWatering(t *testing.T) {
	t.Parallel()
	src := modules.Of(home.Deps{}, []modules.Module{
		{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(home.Deps{})}},
	}).Deps().Src
	if len(src.Sayings) != 1 || src.Sayings[0].Kind != "plant" || src.Sayings[0].Module != example.ID {
		t.Fatalf("sayings: %+v", src.Sayings)
	}
	say := src.Sayings[0]
	if say.Event == "" || len(say.Topics) == 0 {
		t.Errorf("it tells nothing: %+v", say)
	}
	for _, name := range []string{"", "   ", string(make([]byte, 41))} {
		if _, err := say.Add(t.Context(), map[string]string{"name": name}); err == nil {
			t.Errorf("a plant named %q was watered", name)
		}
	}
}
