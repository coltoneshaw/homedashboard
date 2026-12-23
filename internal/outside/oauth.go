package outside

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuth is how a system lets a person give the dashboard their permission:
// where they are sent to say yes, where the answer is traded for tokens, and
// what is asked for. An integration that has one is connected by each parent
// for themselves, from Admin.
type OAuth struct {
	// AuthURL is where the person is sent.
	AuthURL string
	// TokenURL is where a code or a refresh token is traded.
	TokenURL string
	// Scopes are what is asked for, in the system's own words.
	Scopes []string
	// Shared means one connection serves the whole household (a budget),
	// where otherwise each parent has their own (a calendar). Connecting
	// as someone else then replaces the connection there was.
	Shared bool
	// NeedsHTTPS says the system takes only an https redirect address
	// (localhost aside), so Admin says so when PUBLIC_URL is not one.
	NeedsHTTPS bool
	// Params are anything else the system wants on the way there: Google
	// gives a refresh token only when asked with access_type=offline.
	Params map[string]string
}

// Scope is the scopes as they are sent and kept: joined by spaces.
func (o *OAuth) Scope() string { return strings.Join(o.Scopes, " ") }

// AuthorizeURL is the address to send a person to. state comes back with
// them and proves the answer is to this question.
func (o *OAuth) AuthorizeURL(clientID Secret, redirect, state string) string {
	q := url.Values{
		"response_type": {"code"},
		"client_id":     {clientID.Reveal()},
		"redirect_uri":  {redirect},
		"scope":         {o.Scope()},
		"state":         {state},
	}
	for name, value := range o.Params {
		q.Set(name, value)
	}
	return o.AuthURL + "?" + q.Encode()
}

// Token is what a system gives for a code or a refresh token.
type Token struct {
	// Access is sent with each call until it runs out.
	Access Secret
	// Refresh is the lasting permission. Not set when the system kept the
	// one it already gave.
	Refresh Secret
	// Lasts is how long Access is good for.
	Lasts time.Duration
	// Scope is what was granted, "" when the system did not say.
	Scope string
}

// Exchange trades the code a person came back with for tokens.
func (c *Client) Exchange(ctx context.Context, o *OAuth, clientID, clientSecret Secret, redirect, code string) (Token, error) {
	return c.token(ctx, o, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"client_id":     {clientID.Reveal()},
		"client_secret": {clientSecret.Reveal()},
	})
}

// Refresh trades a lasting permission for a new access token. ErrRevoked
// when the system no longer honors it.
func (c *Client) Refresh(ctx context.Context, o *OAuth, clientID, clientSecret, refresh Secret) (Token, error) {
	return c.token(ctx, o, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refresh.Reveal()},
		"client_id":     {clientID.Reveal()},
		"client_secret": {clientSecret.Reveal()},
	})
}

func (c *Client) token(ctx context.Context, o *OAuth, form url.Values) (Token, error) {
	var sent []Secret
	for _, name := range []string{"client_secret", "refresh_token", "code"} {
		if v := form.Get(name); v != "" {
			sent = append(sent, NewSecret(v))
		}
	}
	got, err := c.send(ctx, Call{Method: http.MethodPost, URL: o.TokenURL, Form: form, NoRedirect: true, Redact: sent})
	if err != nil {
		return Token{}, err
	}
	switch {
	case got.status == http.StatusBadRequest || got.status == http.StatusUnauthorized:
		// The answer says which of several reasons; none of them is one
		// the server can mend, and the body may quote what was sent.
		return Token{}, fmt.Errorf("outside: %s would not give a token (%d): %w", got.host, got.status, ErrRevoked)
	case got.status < 200 || got.status > 299:
		return Token{}, fmt.Errorf("outside: %s answered %d for a token: %w", got.host, got.status, ErrUnreachable)
	}
	var body struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(got.raw, &body); err != nil || body.AccessToken == "" {
		return Token{}, fmt.Errorf("outside: %s did not send a token: %w", got.host, ErrUnreachable)
	}
	lasts := time.Duration(body.ExpiresIn) * time.Second
	if lasts <= 0 {
		lasts = time.Hour
	}
	return Token{
		Access: NewSecret(body.AccessToken), Refresh: NewSecret(body.RefreshToken), Lasts: lasts, Scope: body.Scope,
	}, nil
}
