package money

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// The field a read says needs a choice is one the integration declares, as a
// choice, or Admin has nothing to show for it.
func TestNeedsChoiceNamesADeclaredField(t *testing.T) {
	t.Parallel()
	for _, in := range New(home.Deps{}).Integrations() {
		found := false
		for _, f := range in.Fields {
			found = found || (f.Key == budgetField && f.Choices != nil)
		}
		if !found {
			t.Errorf("%s: no choice field %q for needs.field", in.Key, budgetField)
		}
	}
}
