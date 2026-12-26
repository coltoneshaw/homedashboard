package yahoo_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/feeds/yahoo"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

type fake struct {
	mu    sync.Mutex
	paths []string
	query []string
}

func (f *fake) asked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func serve(t *testing.T, f *fake, answer func(sym string, w http.ResponseWriter)) *yahoo.Provider {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.EscapedPath())
		f.query = append(f.query, r.URL.RawQuery)
		f.mu.Unlock()
		answer(strings.TrimPrefix(r.URL.EscapedPath(), "/chart/"), w)
	}))
	// Every server's Close empties the shared http.DefaultTransport pool,
	// another test's too. An answer with no body (the bare 404) goes to that
	// pool before its caller has it, and is lost if the pool is emptied then.
	// A connection that is not kept never goes there.
	srv.Config.SetKeepAlivesEnabled(false)
	srv.Start()
	t.Cleanup(srv.Close)
	return yahoo.NewAt(srv.URL + "/chart/")
}

func conn() *outside.Conn {
	return outside.NewConn(yahoo.Key, nil, outside.Secrets{}, outside.NewClient("test"))
}

func file(t *testing.T, name string, w http.ResponseWriter) {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

func TestAQuoteIsRead(t *testing.T) {
	t.Parallel()
	f := &fake{}
	p := serve(t, f, func(_ string, w http.ResponseWriter) { file(t, "aapl.json", w) })
	got, err := p.Quotes(context.Background(), conn(), []string{"AAPL"})
	if err != nil || len(got) != 1 {
		t.Fatalf("%v %v", got, err)
	}
	q := got[0]
	if q.Symbol != "AAPL" || q.Name != "Apple Inc." || q.Price != 241.3 || q.Previous != 238.44 || q.Low != 237.9 || q.High != 242.1 {
		t.Errorf("quote = %+v", q)
	}
	if len(q.Line) != 3 {
		t.Errorf("line = %v, want the null dropped", q.Line)
	}
	if f.query[0] != "interval=5m&range=1d" {
		t.Errorf("query = %q", f.query[0])
	}
}

func TestASymbolIsOnlyEverOnePathSegment(t *testing.T) {
	t.Parallel()
	f := &fake{}
	p := serve(t, f, func(_ string, w http.ResponseWriter) { file(t, "notfound.json", w) })
	_, err := p.Quotes(context.Background(), conn(), []string{"../../x?a=b#c", "A/B", "BRK.B", "^GSPC"})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range f.asked() {
		rest := strings.TrimPrefix(path, "/chart/")
		if strings.Contains(rest, "/") || !strings.HasPrefix(path, "/chart/") {
			t.Errorf("path %q is more than one segment under the fixed address", path)
		}
	}
	if len(f.query) != 4 || f.query[0] != "interval=5m&range=1d" {
		t.Errorf("queries = %v", f.query)
	}
}

func TestAnUnknownSymbolIsLeftOut(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		symbols []string
		answer  func(sym string, w http.ResponseWriter)
		want    []string
	}{
		{"a not-found body", []string{"ZZZZ", "AAPL"}, func(sym string, w http.ResponseWriter) {
			if sym == "AAPL" {
				file(t, "aapl.json", w)
				return
			}
			file(t, "notfound.json", w)
		}, []string{"AAPL"}},
		{"a 404 status", []string{"ZZZZ"}, func(_ string, w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := serve(t, &fake{}, tc.answer)
			got, err := p.Quotes(context.Background(), conn(), tc.symbols)
			if err != nil || len(got) != len(tc.want) {
				t.Fatalf("%v %v", got, err)
			}
			for i, sym := range tc.want {
				if got[i].Symbol != sym {
					t.Errorf("quote %d = %s, want %s", i, got[i].Symbol, sym)
				}
			}
		})
	}
}

func TestARateLimitFailsAndStopsAsking(t *testing.T) {
	t.Parallel()
	f := &fake{}
	p := serve(t, f, func(_ string, w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) })
	_, err := p.Quotes(context.Background(), conn(), []string{"AAPL", "MSFT", "VTI"})
	if !errors.Is(err, outside.ErrUnreachable) {
		t.Fatalf("err = %v", err)
	}
	if n := len(f.asked()); n != 1 {
		t.Errorf("%d calls after a 429, want 1", n)
	}
}

func TestAMalformedAnswerFails(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		answer func(sym string, w http.ResponseWriter)
	}{
		{"not json", func(_ string, w http.ResponseWriter) { file(t, "malformed.json", w) }},
		{"a quote with no price", func(_ string, w http.ResponseWriter) {
			_, _ = w.Write([]byte(`{"chart":{"result":[{"meta":{}}]}}`))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := serve(t, &fake{}, tc.answer)
			if _, err := p.Quotes(context.Background(), conn(), []string{"AAPL"}); !errors.Is(err, outside.ErrUnreachable) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestASlowAnswerTimesOut(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	t.Cleanup(srv.Close)
	p := yahoo.NewAt(srv.URL + "/chart/")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := p.Quotes(ctx, conn(), []string{"AAPL"}); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("err = %v", err)
	}
}

func TestCheckAsksNothing(t *testing.T) {
	t.Parallel()
	f := &fake{}
	p := serve(t, f, func(string, http.ResponseWriter) {})
	if err := p.Check(context.Background(), conn()); err != nil || len(f.asked()) != 0 {
		t.Errorf("err %v, calls %v", err, f.asked())
	}
}
