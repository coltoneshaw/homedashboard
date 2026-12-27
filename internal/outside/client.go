package outside

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// What a call is held to unless the client says otherwise.
const (
	defaultTimeout = 10 * time.Second
	// largeTimeout is how long a call that said its answer would be large
	// is given.
	largeTimeout = 90 * time.Second
	// maxBody is the most of an answer that is read. An outside system that
	// sends more is not answering the question that was asked.
	maxBody = 4 << 20
	// maxLargeBody is the most that is read of an answer a call said
	// would be large.
	maxLargeBody = 32 << 20
)

// Client is the one HTTP client for outside systems. Every call carries the
// caller's context, is cut off after a timeout, reads a bounded body, and
// fails as ErrRefused or ErrUnreachable with the system's host and status
// and never its body or the credentials that were sent.
type Client struct {
	http      *http.Client
	userAgent string
	// routes sends calls somewhere else by the start of their address. Only
	// a test sets it, to stand a server of its own in for the real one.
	routes map[string]string
}

// client is the HTTP client for a call: a copy with the call's own limit, or
// the longer one for a large answer, when it has either.
func (c *Client) client(limit time.Duration) *http.Client {
	if limit <= 0 {
		return c.http
	}
	patient := *c.http
	patient.Timeout = limit
	return &patient
}

// NewClient builds the client. version names the build in the User-Agent.
func NewClient(version string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: defaultTimeout,
			// An outside system that redirects is followed only so far, never
			// from https down to http, and never on a token call.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if noRedirect(req.Context()) {
					return http.ErrUseLastResponse
				}
				if sameHostOnly(req.Context()) && req.URL.Host != via[0].URL.Host {
					return http.ErrUseLastResponse
				}
				if via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
					return fmt.Errorf("outside: refusing a redirect from https to %s", req.URL.Scheme)
				}
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		userAgent: "homedashboard/" + version,
	}
}

// InHouse is a copy of the client for a system that runs inside the
// household (home.Integration.InHouse): it never goes through a proxy,
// never follows a redirect, and dials only a loopback or private address,
// so what it carries cannot leave the house.
func (c *Client) InHouse() *Client {
	dialer := &net.Dialer{Timeout: defaultTimeout, Control: inHouseOnly}
	return &Client{
		http: &http.Client{
			Timeout: defaultTimeout,
			Transport: &http.Transport{
				Proxy:               nil,
				DialContext:         dialer.DialContext,
				TLSHandshakeTimeout: defaultTimeout,
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		userAgent: c.userAgent,
		routes:    c.routes,
	}
}

// errNotInHouse is a dial to an address outside the household.
var errNotInHouse = errors.New("outside: refusing an address outside the house")

// inHouseOnly lets a dial through only to a loopback or private address
// (RFC 1918, fc00::/7). It runs on the address being dialed, after the
// name is looked up, so a name cannot point it elsewhere.
func inHouseOnly(_, address string, _ syscall.RawConn) error {
	got, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotInHouse, err)
	}
	addr := got.Addr().Unmap()
	if addr.IsLoopback() || addr.IsPrivate() {
		return nil
	}
	return errNotInHouse
}

// Call is one request: where, and how it proves who is asking.
type Call struct {
	// Method is GET unless set.
	Method string
	// URL is the whole address.
	URL string
	// Bearer is sent as "Authorization: Bearer ...", when set. A call made
	// with Conn.JSON for a system a person authorized carries theirs
	// without it being set here.
	Bearer Secret
	// Header is anything else the system wants: an API key under its own
	// name. Secrets are revealed by the caller, here and nowhere else.
	Header http.Header
	// Body is sent as JSON, when not nil.
	Body any
	// Form is sent as a form, when not nil and there is no Body.
	Form url.Values
	// Raw is sent as it is, with ContentType, when there is no Body or Form.
	Raw []byte
	// ContentType names what Raw is.
	ContentType string
	// NoRedirect says a redirect is not followed: the call carries a
	// credential in its body (a token call).
	NoRedirect bool
	// SameHost says a redirect is followed only within the host the call
	// was made to. It is for a system whose address a parent typed and that
	// takes a key in a header: Go forwards such a header to wherever a
	// redirect leads, so the call must not be led away.
	SameHost bool
	// Redact are secrets sent in the body, which a note that repeats
	// them must not be kept with.
	Redact []Secret
	// NoNote keeps no reason for a refusal: the status stays, the system's
	// own words do not. For a call whose body is something that must be
	// kept nowhere, which a system may quote back in part.
	NoNote bool
	// HidePath keeps the address's path out of the trace, and so out of the
	// log, and out of every error: for a system whose path is itself the
	// credential, as a push service's is. The host is kept.
	HidePath bool
	// Large says the answer may be many megabytes: a year of something,
	// read whole. More of it is read before it is given up on.
	Large bool
	// Timeout is how long this one call may take, in place of the client's
	// limit (10s, or longer for a Large one). For a system known to be slow
	// to answer some calls, as a model loading is.
	Timeout time.Duration
	// Most caps the answer's size in bytes below the usual limit, when set:
	// for a system whose whole answer is known to be small.
	Most int
}

// limit is how long this call may take when that is not the client's own
// limit: its Timeout, or else the longer one for a large answer. 0 is the
// client's.
func (call *Call) limit() time.Duration {
	if call.Timeout > 0 {
		return call.Timeout
	}
	if call.Large {
		return largeTimeout
	}
	return 0
}

// answer is what came back from a call that was answered at all.
type answer struct {
	method, host string
	status       int
	raw          []byte
}

// JSON makes a call and reads the answer as JSON into out, which may be nil
// to ignore it.
func (c *Client) JSON(ctx context.Context, call Call, out any) error {
	got, err := c.send(ctx, call)
	if err != nil {
		return err
	}
	switch {
	case got.status == http.StatusUnauthorized || got.status == http.StatusForbidden:
		return got.refusal()
	case got.status < 200 || got.status > 299:
		return fmt.Errorf("outside: %s %s answered %d: %w: %w", got.method, got.host, got.status, statusError(got.status), ErrUnreachable)
	}
	return got.decode(out)
}

// statusError carries the status of an answer that was not a success, so a
// client can tell "not found" and "slow down" from "down" (StatusOf).
type statusError int

func (e statusError) Error() string { return fmt.Sprintf("status %d", int(e)) }

// StatusOf is the HTTP status of a call that failed with an answer, or 0 when
// the failure was not an answer (nothing came back, or it was unreadable).
func StatusOf(err error) int {
	var s statusError
	if errors.As(err, &s) {
		return int(s)
	}
	return 0
}

// Bytes makes a call and returns the answer's body as it came, for a system
// that answers in something other than JSON (a feed of XML). Set
// Call.Header "Accept" to say what is wanted. Failures are as JSON's.
func (c *Client) Bytes(ctx context.Context, call Call) ([]byte, error) {
	got, err := c.send(ctx, call)
	if err != nil {
		return nil, err
	}
	switch {
	case got.status == http.StatusUnauthorized || got.status == http.StatusForbidden:
		return nil, got.refusal()
	case got.status < 200 || got.status > 299:
		return nil, fmt.Errorf("outside: %s %s answered %d: %w: %w", got.method, got.host, got.status, statusError(got.status), ErrUnreachable)
	}
	return got.raw, nil
}

// refusal is the error for a 401 or 403. Only a 403 is read for the name of
// a missing permission, and only that name is kept of its body.
func (a answer) refusal() error {
	r := refusal{method: a.method, host: a.host, status: a.status}
	if a.status == http.StatusForbidden {
		r.permission = permissionIn(a.raw)
	}
	return r
}

func (a answer) decode(out any) error {
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(a.raw, out); err != nil {
		return fmt.Errorf("outside: %s %s did not send the JSON that was asked for: %w", a.method, a.host, ErrUnreachable)
	}
	return nil
}

// send makes a call and reads what came back, whatever its status.
func (c *Client) send(ctx context.Context, call Call) (answer, error) {
	target, err := url.Parse(call.URL)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		if call.HidePath {
			return answer{}, fmt.Errorf("outside: that is not an address: %w", ErrNotConfigured)
		}
		return answer{}, fmt.Errorf("outside: %q is not an address: %w", call.URL, ErrNotConfigured)
	}
	got := answer{method: call.Method, host: target.Host}
	if got.method == "" {
		got.method = http.MethodGet
	}
	var (
		body        io.Reader
		contentType string
	)
	switch {
	case call.Body != nil:
		raw, err := json.Marshal(call.Body)
		if err != nil {
			return got, fmt.Errorf("outside: encode request to %s: %w", got.host, err)
		}
		body, contentType = bytes.NewReader(raw), "application/json"
	case call.Form != nil:
		body, contentType = strings.NewReader(call.Form.Encode()), "application/x-www-form-urlencoded"
	case call.Raw != nil:
		body, contentType = bytes.NewReader(call.Raw), call.ContentType
	}
	address := c.routed(target.String())
	if address != target.String() {
		ctx = withRouted(ctx)
	}
	req, err := http.NewRequestWithContext(ctx, got.method, address, body)
	if err != nil {
		if call.HidePath {
			return got, fmt.Errorf("outside: build request to %s: %w", got.host, ErrNotConfigured)
		}
		return got, fmt.Errorf("outside: build request to %s: %w", got.host, err)
	}
	for name, values := range call.Header {
		req.Header[name] = values
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("User-Agent", c.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if call.Bearer.IsSet() {
		req.Header.Set("Authorization", "Bearer "+call.Bearer.Reveal())
	}

	if call.NoRedirect {
		ctx = withNoRedirect(ctx)
		req = req.WithContext(ctx)
	}
	if call.SameHost {
		ctx = withSameHost(ctx)
		req = req.WithContext(ctx)
	}
	began := time.Now()
	made := Made{Method: got.method, Host: target.Host, Path: target.Path}
	if call.HidePath {
		made.Path = ""
	}
	defer func() {
		made.Took = time.Since(began)
		record(ctx, made)
	}()
	limit := call.limit()
	if limit > 0 {
		// The client's own limit stays the ceiling for every other call.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, limit)
		defer cancel()
		req = req.WithContext(ctx)
	}
	res, err := c.client(limit).Do(req)
	if err != nil {
		// The transport's error can quote the URL, and a URL can carry a
		// key in its query. Say where and no more. A caller that gave up is
		// the one thing worth keeping: it is a sentinel and quotes nothing.
		if errors.Is(err, context.Canceled) {
			return got, fmt.Errorf("outside: %s %s did not answer: %w: %w", got.method, got.host, ErrUnreachable, context.Canceled)
		}
		var timeout net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
			return got, fmt.Errorf("outside: %s %s did not answer: %w", got.method, got.host, ErrUnreachable)
		}
		return got, fmt.Errorf("outside: %s %s did not answer: %w: %w", got.method, got.host, ErrUnreachable, ErrNoAnswer)
	}
	defer func() { _ = res.Body.Close() }()
	got.status, made.Status = res.StatusCode, res.StatusCode
	most := maxBody
	if call.Large {
		most = maxLargeBody
	}
	if call.Most > 0 && call.Most < most {
		most = call.Most
	}
	got.raw, err = io.ReadAll(io.LimitReader(res.Body, int64(most)+1))
	if got.status > 299 && err == nil && !call.NoNote {
		made.Note = reasonIn(got.raw, append([]Secret{call.Bearer}, call.Redact...)...)
	}
	if err == nil && len(got.raw) > most {
		return got, fmt.Errorf("outside: %s %s sent an answer that could not be read: %w: %w", got.method, got.host, ErrUnreachable, ErrTooBig)
	}
	if err != nil {
		return got, fmt.Errorf("outside: %s %s sent an answer that could not be read: %w", got.method, got.host, ErrUnreachable)
	}
	return got, nil
}

// routed is where a call really goes: its own address, unless a test has
// stood a server in for the start of it. The longest matching start wins, so
// a whole host and one path of it can both be routed.
func (c *Client) routed(address string) string {
	best := ""
	for from := range c.routes {
		if strings.HasPrefix(address, from) && len(from) > len(best) {
			best = from
		}
	}
	if best == "" {
		return address
	}
	return c.routes[best] + strings.TrimPrefix(address, best)
}

type noRedirectKey struct{}

func withNoRedirect(ctx context.Context) context.Context {
	return context.WithValue(ctx, noRedirectKey{}, true)
}

func noRedirect(ctx context.Context) bool {
	v, _ := ctx.Value(noRedirectKey{}).(bool)
	return v
}

type sameHostKey struct{}

func withSameHost(ctx context.Context) context.Context {
	return context.WithValue(ctx, sameHostKey{}, true)
}

func sameHostOnly(ctx context.Context) bool {
	v, _ := ctx.Value(sameHostKey{}).(bool)
	return v
}
