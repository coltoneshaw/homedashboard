// Package push is a stand-in for the push services a browser subscribes with
// (Google's, Mozilla's and Apple's). It takes any push and answers 201, as they
// do, and sends nothing on. It keeps nothing: a push's address is a secret. It
// is for tests alone. `make mock` does not run it, and no MOCK_ variable may
// send the server to it, since a phone's address is only ever a real one.
package push

import (
	"io"
	"net/http"
	"time"
)

// Addresses are the push services the server may call. Apple also hands out
// hosts below push.apple.com, which the last one stands for.
func Addresses() []string {
	return []string{
		"https://fcm.googleapis.com",
		"https://updates.push.services.mozilla.com",
		"https://web.push.apple.com",
		"https://api.push.apple.com",
	}
}

// New is the stand-in. Its signature is every stand-in's; it has no clock.
func New(func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, 4096)); err != nil {
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	return mux
}
