package httpapi

import "testing"

func TestStampVersion(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, shell, version, want string
	}{
		{
			"into the head", `<html><head><title>x</title></head></html>`, "v1.2.3",
			`<html><head><meta name="app-version" content="v1.2.3" /><title>x</title></head></html>`,
		},
		{"escaped", `<head></head>`, `a"<b`, `<head><meta name="app-version" content="a&#34;&lt;b" /></head>`},
		{"no head", `<html></html>`, "v1", `<html></html>`},
		{"no version", `<head></head>`, "", `<head></head>`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := string(stampVersion([]byte(c.shell), c.version)); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
