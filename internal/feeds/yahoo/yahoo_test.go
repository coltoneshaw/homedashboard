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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.EscapedPath())
		f.query = append(f.query, r.URL.RawQuery)
		f.mu.Unlock()
		answer(strings.TrimPrefix(r.URL.EscapedPath(), "/chart/"), w)
	}))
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
	f := &fake{}
	p := serve(t, f, func(sym string, w http.ResponseWriter) {
		if sym == "AAPL" {
			file(t, "aapl.json", w)
			return
		}
		file(t, "notfound.json", w)
	})
	got, err := p.Quotes(context.Background(), conn(), []string{"ZZZZ", "AAPL"})
	if err != nil || len(got) != 1 || got[0].Symbol != "AAPL" {
		t.Fatalf("%v %v", got, err)
	}
	// A 404 status is also "unknown".
	p = serve(t, &fake{}, func(_ string, w http.ResponseWriter) { w.WriteHeader(http.StatusNotFound) })
	if got, err := p.Quotes(context.Background(), conn(), []string{"ZZZZ"}); err != nil || len(got) != 0 {
		t.Fatalf("%v %v", got, err)
	}
}

func TestARateLimitFailsAndStopsAsking(t *testing.T) {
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
	p := serve(t, &fake{}, func(_ string, w http.ResponseWriter) { file(t, "malformed.json", w) })
	if _, err := p.Quotes(context.Background(), conn(), []string{"AAPL"}); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("err = %v", err)
	}
	p = serve(t, &fake{}, func(_ string, w http.ResponseWriter) { _, _ = w.Write([]byte(`{"chart":{"result":[{"meta":{}}]}}`)) })
	if _, err := p.Quotes(context.Background(), conn(), []string{"AAPL"}); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("a quote with no price: err = %v", err)
	}
}

func TestASlowAnswerTimesOut(t *testing.T) {
	p := serve(t, &fake{}, func(_ string, w http.ResponseWriter) { time.Sleep(2 * time.Second) })
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := p.Quotes(ctx, conn(), []string{"AAPL"}); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("err = %v", err)
	}
}

func TestCheckAsksNothing(t *testing.T) {
	f := &fake{}
	p := serve(t, f, func(string, http.ResponseWriter) {})
	if err := p.Check(context.Background(), conn()); err != nil || len(f.asked()) != 0 {
		t.Errorf("err %v, calls %v", err, f.asked())
	}
}
