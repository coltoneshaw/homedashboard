package outside

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestATokenCallDoesNotFollowARedirect(t *testing.T) {
	t.Parallel()
	var landed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		landed.Store(true)
		_, _ = w.Write([]byte(`{"access_token":"a"}`))
	}))
	t.Cleanup(target.Close)
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(system.Close)

	client := NewClient("test")
	o := &OAuth{TokenURL: system.URL + "/token"}
	_, err := client.Refresh(t.Context(), o, NewSecret("id"), NewSecret("shh"), NewSecret("rt"))
	if err == nil {
		t.Fatal("a redirected token call gave a token")
	}
	if landed.Load() {
		t.Fatal("the token call was followed to the redirect target")
	}
}

func TestACallRefusesToDropFromHTTPSToHTTP(t *testing.T) {
	t.Parallel()
	var landed atomic.Bool
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		landed.Store(true)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(plain.Close)
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	t.Cleanup(secure.Close)

	client := NewClient("test")
	client.http.Transport = secure.Client().Transport
	err := client.JSON(t.Context(), Call{URL: secure.URL, Bearer: NewSecret("sesame")}, nil)
	if !errors.Is(err, ErrUnreachable) {
		t.Fatalf("a downgrade: %v, want ErrUnreachable", err)
	}
	if landed.Load() {
		t.Fatal("the call was followed from https to http")
	}
}

func TestATokenErrorThatEchoesWhatWasSentIsNotKept(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		echo string
		call func(*Client, *OAuth, context.Context)
	}{
		"client secret on refresh": {"the-client-secret", func(c *Client, o *OAuth, ctx context.Context) {
			_, _ = c.Refresh(ctx, o, NewSecret("id"), NewSecret("the-client-secret"), NewSecret("the-refresh-token"))
		}},
		"refresh token on refresh": {"the-refresh-token", func(c *Client, o *OAuth, ctx context.Context) {
			_, _ = c.Refresh(ctx, o, NewSecret("id"), NewSecret("the-client-secret"), NewSecret("the-refresh-token"))
		}},
		"code on exchange": {"the-code", func(c *Client, o *OAuth, ctx context.Context) {
			_, _ = c.Exchange(ctx, o, NewSecret("id"), NewSecret("the-client-secret"), "http://x/cb", "the-code")
		}},
		"client secret on exchange": {"the-client-secret", func(c *Client, o *OAuth, ctx context.Context) {
			_, _ = c.Exchange(ctx, o, NewSecret("id"), NewSecret("the-client-secret"), "http://x/cb", "the-code")
		}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error_description":"bad value ` + tc.echo + `"}`))
			}))
			t.Cleanup(system.Close)
			ctx, trace := Traced(t.Context())
			tc.call(NewClient("test"), &OAuth{TokenURL: system.URL}, ctx)
			made, _ := trace.Made()
			if len(made) != 1 {
				t.Fatalf("calls traced: %d", len(made))
			}
			if made[0].Note != "" {
				t.Errorf("a note kept the echo: %q", made[0].Note)
			}
		})
	}
}

func TestAHeldRotatedTokenIsDroppedOnceTheRowWasRewritten(t *testing.T) {
	t.Parallel()
	r, err := NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	r.HoldRotated(7, "sealed-old", "sealed-held")
	if got, ok := r.Rotated(7, "sealed-old"); !ok || got != "sealed-held" {
		t.Fatalf("while the row is unchanged: %q, %v", got, ok)
	}
	// A reconnect wrote the row: the held token belongs to the old grant.
	if got, ok := r.Rotated(7, "sealed-new-grant"); ok {
		t.Fatalf("a held token overrode a reconnect: %q", got)
	}
	if _, ok := r.Rotated(7, "sealed-old"); ok {
		t.Fatal("a stale held token was kept")
	}
}

func TestMostCapsTheAnswerASystemMaySend(t *testing.T) {
	t.Parallel()
	system := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"words":"` + strings.Repeat("a", 100) + `"}`))
	}))
	t.Cleanup(system.Close)

	cases := []struct {
		name string
		most int
		ok   bool
	}{
		{"no cap", 0, true},
		{"room enough", 200, true},
		{"too small", 50, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			err := NewClient("test").JSON(t.Context(), Call{URL: system.URL, Most: c.most}, nil)
			if c.ok && err != nil {
				t.Fatalf("a %d byte cap refused the answer: %v", c.most, err)
			}
			if !c.ok && !errors.Is(err, ErrUnreachable) {
				t.Fatalf("a %d byte cap: %v, want ErrUnreachable", c.most, err)
			}
		})
	}
}
