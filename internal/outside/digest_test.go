package outside

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func digestRuntime(t *testing.T, fill string) *Runtime {
	t.Helper()
	r, err := NewRuntime("test", base64.StdEncoding.EncodeToString([]byte(strings.Repeat(fill, 32))))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A digest is the same for the same key, purpose and value, and different
// when any one of them is.
func TestDigestIsKeyedByTheSealKeyAndThePurpose(t *testing.T) {
	t.Parallel()
	digest := func(fill, purpose, value string) string {
		t.Helper()
		got, err := digestRuntime(t, fill).Digest(purpose, value)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 43 || strings.Contains(got, value) {
			t.Fatalf("Digest = %q, want 43 characters that do not hold the value", got)
		}
		return got
	}
	base := digest("a", "one", "value")
	for _, tc := range []struct {
		name, fill, purpose, value string
		same                       bool
	}{
		{"the same again", "a", "one", "value", true},
		{"another seal key", "b", "one", "value", false},
		{"another purpose", "a", "two", "value", false},
		{"another value", "a", "one", "other", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := digest(tc.fill, tc.purpose, tc.value); (got == base) != tc.same {
				t.Errorf("same = %v, want %v", got == base, tc.same)
			}
		})
	}
}

func TestDigestNeedsASealKey(t *testing.T) {
	t.Parallel()
	r, err := NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Digest("one", "value"); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("Digest without a seal key = %v, want ErrNotConfigured", err)
	}
}
