package httpapi

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/kit"
)

// A locked screen answers 423 to a change. Only these operations pass it:
// signing in and out, enrolling with a link, and three that change nothing,
// reading a sentence aloud (q376), placing a typed sentence (q464) and hearing
// the microphone on the home server (q654). A new one is a change to this list
// and to CLAUDE.md's kid lock line, with the owner's word.
func TestOnlyTheListedOperationsPassKidLock(t *testing.T) {
	t.Parallel()
	want := []string{
		"DELETE /session/pin",
		"POST /session/device",
		"POST /session/face",
		"POST /session/pin",
		"POST /speech/say",
		"POST /voice/hear",
		"POST /voice/listen",
	}
	var got []string
	for _, o := range operations(t, newTestServer(t)) {
		if kit.WorksLocked(o.op) {
			got = append(got, o.method+" "+o.path)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("operations that pass kid lock:\n got %q\nwant %q", got, want)
	}
}
