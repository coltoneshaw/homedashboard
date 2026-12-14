// Package httpserver builds the http.Server, so its timeouts are written in
// one place and a test can start the same server the process does.
package httpserver

import (
	"net/http"
	"time"
)

// Timeouts are the four limits an http.Server puts on a connection.
type Timeouts struct {
	// ReadHeader bounds reading a request's headers.
	ReadHeader time.Duration
	// Read bounds reading a whole request.
	Read time.Duration
	// Write bounds writing a response. The event stream outlives it on
	// purpose: it moves its own deadline forward with every message.
	Write time.Duration
	// Idle bounds how long a keep-alive connection waits for its next
	// request.
	Idle time.Duration
}

// Defaults are the limits the server runs with.
var Defaults = Timeouts{
	ReadHeader: 10 * time.Second,
	Read:       30 * time.Second,
	Write:      60 * time.Second,
	Idle:       120 * time.Second,
}

// New builds a server for handler on addr. It does not start it.
func New(addr string, handler http.Handler, t Timeouts) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: t.ReadHeader,
		ReadTimeout:       t.Read,
		WriteTimeout:      t.Write,
		IdleTimeout:       t.Idle,
	}
}
