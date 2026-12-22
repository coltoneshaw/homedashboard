package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

// The read-side facts a screen shows, worked out from who is signed in.

func TestWhoCanChangeAnEntry(t *testing.T) {
	t.Parallel()
	finn, wren, alex := int64(3), int64(4), int64(1)
	signedIn := func(id int64, role string) auth.Principal {
		return auth.Principal{Kind: auth.KindPIN, PersonID: id, Role: role}
	}
	own := entryRow{PersonID: &finn, RecordedByID: &finn, Origin: "hand"}
	byAlex := entryRow{PersonID: &finn, RecordedByID: &alex, Origin: "hand"}
	household := entryRow{RecordedByID: &finn, Origin: "hand"}
	fed := entryRow{PersonID: &finn, RecordedByID: &finn, Origin: "module"}
	tests := []struct {
		name  string
		who   auth.Principal
		entry entryRow
		want  bool
	}{
		{"the person it is for", signedIn(finn, auth.RoleKid), own, true},
		{"someone who is neither", signedIn(wren, auth.RoleKid), own, false},
		{"whoever entered it", signedIn(alex, auth.RoleParent), byAlex, true},
		{"a parent, who did not", signedIn(alex, auth.RoleParent), own, true},
		{"a household entry, by its enterer", signedIn(finn, auth.RoleKid), household, true},
		{"a household entry, by another kid", signedIn(wren, auth.RoleKid), household, false},
		{"an entry a module fed in", signedIn(alex, auth.RoleParent), fed, false},
		{"a bare screen", auth.Principal{Kind: auth.KindDevice}, own, false},
		{"a token", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, own, false},
		{"a sign-in linked to nobody", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent}, own, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := canChange(tc.who, tc.entry); got != tc.want {
				t.Fatalf("canChange = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWhoCanLogATrack(t *testing.T) {
	t.Parallel()
	finn, wren, alex := int64(3), int64(4), int64(1)
	signedIn := func(id int64, role string) auth.Principal {
		return auth.Principal{Kind: auth.KindPIN, PersonID: id, Role: role}
	}
	kidsTrack, shared := trackRow{PersonID: &finn}, trackRow{}
	tests := []struct {
		name  string
		who   auth.Principal
		track trackRow
		ids   []int64
		want  bool
	}{
		{"a kid on their own", signedIn(finn, auth.RoleKid), kidsTrack, []int64{finn}, true},
		{"a kid on another's", signedIn(wren, auth.RoleKid), kidsTrack, []int64{finn}, false},
		{"a parent for a kid", signedIn(alex, auth.RoleParent), kidsTrack, []int64{finn}, true},
		{"an owner of a shared one", signedIn(finn, auth.RoleKid), shared, []int64{finn, wren}, true},
		{"a parent who does not own a shared one", signedIn(alex, auth.RoleParent), shared, []int64{finn, wren}, false},
		{"a bare screen", auth.Principal{Kind: auth.KindDevice}, shared, []int64{finn}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := canLog(tc.who, tc.track, tc.ids); got != tc.want {
				t.Fatalf("canLog = %v, want %v", got, tc.want)
			}
		})
	}
}
