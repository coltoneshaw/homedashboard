package kit_test

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// SentenceOf is what Fail would tell the person, as a sentence: a module's own
// refusal in its words, the house's words for a forbidden or missing thing, and
// a plain failure for anything Fail would answer 500, with none of the error.
func TestSentenceOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"a refusal", kit.Refuse("The list is full."), "The list is full."},
		{"invalid", kit.Invalid("Give the item a name."), "Give the item a name."},
		{"forbidden", home.ErrForbidden, "You cannot see or change this."},
		{"needs a parent", kit.NeedsParent(), "This needs a parent."},
		{"not found", store.ErrNotFound, "Not found"},
		{"wrapped", errors.Join(errors.New("meals: add"), kit.Refuse("The list is full.")), "The list is full."},
		{"unknown, which carries words that are not for the person", errors.New("insert zebra-quartz: broken"), "That did not work."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := kit.SentenceOf(t.Context(), tc.err); got != tc.want {
				t.Errorf("sentence %q, want %q", got, tc.want)
			}
		})
	}
}
