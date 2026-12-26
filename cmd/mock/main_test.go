package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// "all" serves every stand-in on one address: each answers on the paths of
// its own system, and nothing else is there.
func TestAllServesBothStandIns(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(standIns["all"](time.Now))
	t.Cleanup(server.Close)
	for _, tc := range []struct {
		name, method, path string
		want               int
	}{
		{"YNAB's sign-in", http.MethodGet, "/oauth/authorize", http.StatusBadRequest},
		{"YNAB's budgets", http.MethodGet, "/v1/plans", http.StatusUnauthorized},
		{"Google's sign-in", http.MethodGet, "/o/oauth2/v2/auth", http.StatusBadRequest},
		{"Google's token", http.MethodPost, "/token", http.StatusUnauthorized},
		{"Google's calendars", http.MethodGet, "/calendar/v3/users/me/calendarList", http.StatusUnauthorized},
		{"Immich's albums", http.MethodGet, "/api/albums", http.StatusUnauthorized},
		{"Mealie's recipes", http.MethodGet, "/api/recipes", http.StatusUnauthorized},
		{"Seerr's status", http.MethodGet, "/api/v1/auth/me", http.StatusUnauthorized},
		{"Seerr's posters", http.MethodGet, "/imageproxy/tmdb/t/p/w500/nothing.jpg", http.StatusInternalServerError},
		{"Home Assistant's camera picture", http.MethodGet, "/api/camera_proxy/camera.front_door", http.StatusUnauthorized},
		{"neither's", http.MethodGet, "/elsewhere", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), tc.method, server.URL+tc.path, http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Fatalf("%s answered %d, want %d", tc.path, resp.StatusCode, tc.want)
			}
		})
	}
}
