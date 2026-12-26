package webpush

import (
	"errors"
	"net/url"
	"strings"
)

// ErrEndpoint is an address a push may not be sent to. It never repeats the
// address.
var ErrEndpoint = errors.New("webpush: not the address of a known push service")

// maxEndpoint is the longest address taken.
const maxEndpoint = 1024

// Service is the company whose push service carries a push.
type Service string

// The push services a push may be sent to.
const (
	ServiceApple   Service = "apple"
	ServiceGoogle  Service = "google"
	ServiceMozilla Service = "mozilla"
)

// allowed is every push service. A new one is a release: no setting adds to
// it. below means any host under the name, and not the name itself. Windows is
// not here: its addresses carry their token in a query, and none with a query
// is taken.
var allowed = []struct {
	host    string
	below   bool
	service Service
}{
	{host: "fcm.googleapis.com", service: ServiceGoogle},
	{host: "updates.push.services.mozilla.com", service: ServiceMozilla},
	{host: "web.push.apple.com", service: ServiceApple},
	{host: "push.apple.com", below: true, service: ServiceApple},
}

// Endpoint is the address of one phone at a known push service. The address is
// a secret: whoever has it can reach the phone. It prints as its service.
type Endpoint struct {
	host, path string
	service    Service
}

// ParseEndpoint reads an address a browser gave, and refuses every one that is
// not plain https to a known push service. It is asked when a phone subscribes
// and again before each push.
func ParseEndpoint(raw string) (Endpoint, error) {
	if raw == "" || len(raw) > maxEndpoint || strings.ContainsAny(raw, "?#") {
		return Endpoint{}, ErrEndpoint
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Opaque != "" || u.User != nil {
		return Endpoint{}, ErrEndpoint
	}
	host := strings.ToLower(u.Host)
	if name, port, found := strings.Cut(host, ":"); found {
		if port != "443" {
			return Endpoint{}, ErrEndpoint
		}
		host = name
	}
	service, ok := serviceOf(host)
	if !ok || len(u.EscapedPath()) < 2 {
		return Endpoint{}, ErrEndpoint
	}
	return Endpoint{host: host, path: u.EscapedPath(), service: service}, nil
}

// serviceOf is the push service a lower-case host belongs to.
func serviceOf(host string) (Service, bool) {
	for _, label := range strings.Split(host, ".") {
		if label == "" || strings.HasPrefix(label, "xn--") || strings.Trim(label, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return "", false
		}
	}
	for _, a := range allowed {
		if host == a.host && !a.below || a.below && strings.HasSuffix(host, "."+a.host) {
			return a.service, true
		}
	}
	return "", false
}

// URL is the address, built again from the parts that passed.
func (e Endpoint) URL() string { return e.Origin() + e.path }

// Origin is the push service's own address, with nothing of the phone in it.
func (e Endpoint) Origin() string { return "https://" + e.host }

// Service is whose push service it is.
func (e Endpoint) Service() Service { return e.service }

// String is the service, so an address that reaches a log says nothing.
func (e Endpoint) String() string { return "push endpoint at " + string(e.service) }

// GoString is String, for %#v.
func (e Endpoint) GoString() string { return e.String() }
