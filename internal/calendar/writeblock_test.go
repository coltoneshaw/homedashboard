package calendar

import "testing"

// One function decides whether a calendar can be written to; this drives it
// over every fact it reads.
func TestWriteBlock(t *testing.T) {
	t.Parallel()
	ok := writeFacts{CanWrite: true, Connected: true, Granted: true, Shows: showsEverything}
	with := func(change func(*writeFacts)) writeFacts {
		f := ok
		change(&f)
		return f
	}
	tests := []struct {
		name  string
		facts writeFacts
		want  string
	}{
		{"everything allows it", ok, ""},
		{"a calendar Google lets the parent only read", with(func(f *writeFacts) { f.CanWrite = false }), blockReadOnlyCalendar},
		{"nobody connected", with(func(f *writeFacts) { f.Connected, f.Granted = false, false }), blockNotConnected},
		{"a grant without events", with(func(f *writeFacts) { f.Granted = false }), blockReadOnlyGrant},
		{"a calendar that shows its times", with(func(f *writeFacts) { f.Shows = showsBusy }), blockNotShown},
		{"a hidden calendar", with(func(f *writeFacts) { f.Shows = showsHidden }), blockNotShown},
		{"a private calendar", with(func(f *writeFacts) { f.IsHealth = true }), blockPrivate},
		{"read only beats a missing grant", with(func(f *writeFacts) { f.CanWrite, f.Granted = false, false }), blockReadOnlyCalendar},
		{"no grant beats hidden", with(func(f *writeFacts) { f.Granted, f.Shows = false, showsHidden }), blockReadOnlyGrant},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := writeBlock(tt.facts); got != tt.want {
				t.Fatalf("writeBlock = %q, want %q", got, tt.want)
			}
		})
	}
}

// A grant is read from the scopes saved with it; a row from before they
// were kept has none and is taken to have what was asked.
func TestGrantedEvents(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		scopes string
		want   bool
	}{
		{"nothing saved", "", true},
		{"both", scopeCalendars + " " + scopeEvents, true},
		{"events only", scopeEvents, true},
		{"the broader calendar scope", scopeAll, true},
		{"the broader scope with the list", scopeCalendars + " " + scopeAll, true},
		{"calendar readonly", "https://www.googleapis.com/auth/calendar.readonly", false},
		{"events readonly", scopeEvents + ".readonly", false},
		{"the list only", scopeCalendars, false},
		{"something else", "openid email", false},
		{"a longer address that ends the same", scopeEvents + ".readonly", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := grantedEvents(tt.scopes); got != tt.want {
				t.Fatalf("grantedEvents(%q) = %v, want %v", tt.scopes, got, tt.want)
			}
		})
	}
}
