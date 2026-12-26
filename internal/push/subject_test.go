package push

import "testing"

func TestTheContactIsAMailOrWebAddress(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value string
		ok    bool
	}{
		{"mailto:alex@example.com", true},
		{"https://example.com/contact", true},
		{"alex@example.com", false},
		{"mailto:alex", false},
		{"http://example.com", false},
		{"https://", false},
		{"javascript:alert(1)", false},
	} {
		if err := validSubject(t.Context(), nil, tc.value); (err == nil) != tc.ok {
			t.Errorf("%q: %v, want taken %t", tc.value, err, tc.ok)
		}
	}
}
