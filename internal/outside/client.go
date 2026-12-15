package outside

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// What a call is held to unless the client says otherwise.
const (
	defaultTimeout = 10 * time.Second
	// maxBody is the most of an answer that is read. An outside system that
	// sends more is not answering the question that was asked.
	maxBody = 4 << 20
)

// Client is the one HTTP client for outside systems. Every call carries the
// caller's context, is cut off after a timeout, reads a bounded body, and
// fails as ErrRefused or ErrUnreachable with the system's host and status
// and never its body or the credentials that were sent.
type Client struct {
	http      *http.Client
	userAgent string
}

// NewClient builds the client. version names the build in the User-Agent.
func NewClient(version string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: defaultTimeout,
			// An outside system that redirects is followed only so far.
			CheckRedirect: func(_ *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		userAgent: "homedashboard/" + version,
	}
}

// Call is one request: where, and how it proves who is asking.
type Call struct {
	// Method is GET unless set.
	Method string
	// URL is the whole address.
	URL string
	// Bearer is sent as "Authorization: Bearer ...", when set.
	Bearer Secret
	// Header is anything else the system wants: an API key under its own
	// name. Secrets are revealed by the caller, here and nowhere else.
	Header http.Header
	// Body is sent as JSON, when not nil.
	Body any
}

// JSON makes a call and reads the answer as JSON into out, which may be nil
// to ignore it.
func (c *Client) JSON(ctx context.Context, call Call, out any) error {
	target, err := url.Parse(call.URL)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return fmt.Errorf("outside: %q is not an address: %w", call.URL, ErrNotConfigured)
	}
	method := call.Method
	if method == "" {
		method = http.MethodGet
	}
	var body io.Reader
	if call.Body != nil {
		raw, err := json.Marshal(call.Body)
		if err != nil {
			return fmt.Errorf("outside: encode request to %s: %w", target.Host, err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return fmt.Errorf("outside: build request to %s: %w", target.Host, err)
	}
	for name, values := range call.Header {
		req.Header[name] = values
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if call.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if call.Bearer.IsSet() {
		req.Header.Set("Authorization", "Bearer "+call.Bearer.Reveal())
	}

	res, err := c.http.Do(req)
	if err != nil {
		// The transport's error can quote the URL, and a URL can carry a
		// key in its query. Say where and no more.
		return fmt.Errorf("outside: %s %s did not answer: %w", method, target.Host, ErrUnreachable)
	}
	defer func() { _ = res.Body.Close() }()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return fmt.Errorf("outside: %s %s answered %d: %w", method, target.Host, res.StatusCode, ErrRefused)
	case res.StatusCode < 200 || res.StatusCode > 299:
		return fmt.Errorf("outside: %s %s answered %d: %w", method, target.Host, res.StatusCode, ErrUnreachable)
	}
	if out == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil || len(raw) > maxBody {
		return fmt.Errorf("outside: %s %s sent an answer that could not be read: %w", method, target.Host, ErrUnreachable)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("outside: %s %s did not send the JSON that was asked for: %w", method, target.Host, ErrUnreachable)
	}
	return nil
}
