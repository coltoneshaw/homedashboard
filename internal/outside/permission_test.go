package outside

import (
	"strings"
	"testing"
)

func TestOnlyAPermissionsNameIsTakenFromAnAnswer(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, body, want string }{
		{"immich's answer", `{"message":"Missing required permission: asset.read","error":"Forbidden","statusCode":403}`, "asset.read"},
		{"plain text", "Missing required permission: album.read", "album.read"},
		{"no name", `{"message":"Forbidden resource"}`, ""},
		{"capitals are not a name", `{"message":"Missing required permission: Asset.Read"}`, ""},
		{"words after it stay out", `{"message":"permission: a.b secret-token-abc"}`, "a.b"},
		{"a part too long", `{"message":"permission: ` + strings.Repeat("a", 33) + `.read"}`, ""},
		{"the other part too long", `{"message":"permission: asset.` + strings.Repeat("a", 33) + `"}`, ""},
		{"a part of the longest size", `{"message":"permission: ` + strings.Repeat("a", 32) + `.` + strings.Repeat("b", 32) + `"}`, strings.Repeat("a", 32) + "." + strings.Repeat("b", 32)},
		{"a token of thousands of letters", `{"message":"permission: ` + strings.Repeat("a", 3000) + `.read"}`, ""},
		{"nothing", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := permissionIn([]byte(tc.body))
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if strings.Contains(got, "secret") {
				t.Fatalf("leaked %q", got)
			}
		})
	}
}
