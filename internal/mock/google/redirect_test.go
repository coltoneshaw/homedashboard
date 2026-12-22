package google_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/mock/google"
)

// A code is traded only with the redirect_uri the sign-in was started with,
// as Google asks.
func TestTokenChecksTheRedirectAddress(t *testing.T) {
	t.Parallel()
	const sent = "http://app.test/callback"
	tests := []struct {
		name     string
		signedIn bool
		redirect string
		want     int
	}{
		{"the same address", true, sent, http.StatusOK},
		{"another address", true, "http://app.test/elsewhere", http.StatusBadRequest},
		{"no address", true, "", http.StatusBadRequest},
		{"no sign-in was started", false, sent, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mock := google.New(time.Now)
			if tt.signedIn {
				rec := httptest.NewRecorder()
				mock.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet,
					"/o/oauth2/v2/auth?response_type=code&account=alex&client_id="+google.ClientID+"&redirect_uri="+url.QueryEscape(sent), http.NoBody))
				if rec.Code != http.StatusFound {
					t.Fatalf("sign-in answered %d", rec.Code)
				}
			}
			form := url.Values{
				"grant_type": {"authorization_code"}, "code": {google.CodeFor("alex")}, "redirect_uri": {tt.redirect},
				"client_id": {google.ClientID}, "client_secret": {google.ClientSecret},
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/token", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			mock.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("token answered %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}
