package modules_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/moduletest"
)

// shippedOutputs holds every output key that has shipped and its fixed
// parts: key, kind, unit kind, shape, counting and field keys. A key is
// for good: removing or renaming one, or changing a part, fails the test.
// Adding an output means adding its line here.
var shippedOutputs = []string{
	"chores.jobs_done kind=number unit=count shape=total counting=sum fields=",
	"chores.stars kind=number unit=count shape=level counting= fields=",
	"fitness.miles kind=number unit=distance shape=total counting=sum fields=",
	"fitness.workouts kind=number unit=count shape=total counting=days fields=",
	"money.balance kind=number unit=money shape=level counting= fields=account",
	"money.flow kind=number unit=percent shape=level counting= fields=",
	"money.share kind=number unit=percent shape=level counting= fields=category",
	"money.spending kind=number unit=money shape=total counting=sum fields=categories,group",
}

// TestShippedOutputsOnlyGrow holds the outputs the modules register against
// shippedOutputs. Boards and goals keep an output's key, so a key that
// goes or changes its shape leaves what was built on it empty or wrong.
func TestShippedOutputsOnlyGrow(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	got := map[string]string{}
	for _, o := range env.Modules.Deps().Src.Outputs {
		fields := make([]string, 0, len(o.Fields))
		for _, f := range o.Fields {
			fields = append(fields, f.Key)
		}
		got[o.Key] = fmt.Sprintf("%s kind=%s unit=%s shape=%s counting=%s fields=%s",
			o.Key, o.Kind, o.Unit.Kind, o.Shape, o.Counting, strings.Join(fields, ","))
	}
	kept := map[string]bool{}
	for _, line := range shippedOutputs {
		key, _, _ := strings.Cut(line, " ")
		kept[key] = true
		have, ok := got[key]
		switch {
		case !ok:
			t.Errorf("the output %q is gone: a shipped key is for good, so keep it, and give a change of meaning a new key", key)
		case have != line:
			t.Errorf("the output %q changed from\n  %s\nto\n  %s\na shipped key is for good: its shape only grows, and a change of meaning gets a new key", key, line, have)
		}
	}
	var added []string
	for key, line := range got {
		if !kept[key] {
			added = append(added, line)
		}
	}
	slices.Sort(added)
	for _, line := range added {
		t.Errorf("a new output: add this line to shippedOutputs:\n\t%q,", line)
	}
}
