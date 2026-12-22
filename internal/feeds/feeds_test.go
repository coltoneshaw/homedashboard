package feeds_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/feeds"
	"github.com/coltoneshaw/homedashboard/internal/feeds/source"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// stand is a provider with nothing to set up, answering from memory and
// counting how often it was asked.
type stand struct {
	calls atomic.Int32
	fail  atomic.Bool
}

func (*stand) Integration() (home.Integration, bool) { return home.Integration{}, false }

func (*stand) Check(context.Context, *outside.Conn) error { return nil }

func (s *stand) Headlines(_ context.Context, _ *outside.Conn, feed string, limit int) ([]source.Headline, error) {
	s.calls.Add(1)
	if s.fail.Load() {
		return nil, outside.ErrUnreachable
	}
	all := []source.Headline{{Title: "One " + feed}, {Title: "Two"}, {Title: "Three"}}
	return all[:min(limit, len(all))], nil
}

func (s *stand) Quotes(_ context.Context, _ *outside.Conn, symbols []string) ([]source.Quote, error) {
	s.calls.Add(1)
	if s.fail.Load() {
		return nil, outside.ErrUnreachable
	}
	out := []source.Quote{}
	for _, sym := range symbols {
		if sym != "ZZZ" {
			out = append(out, source.Quote{Symbol: sym, Name: sym, Price: 110, Previous: 100})
		}
	}
	return out, nil
}

func start(t *testing.T, news []source.News, quotes []source.Quotes) *apitest.Env {
	t.Helper()
	return moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{{ID: "basics", Name: "Basic", About: "x", Services: []any{feeds.NewWith(deps, news, quotes)}}}
	}))
}

func get[T any](t *testing.T, env *apitest.Env, path string, want int) T {
	t.Helper()
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil)
	apitest.WantStatus(t, resp, want)
	if want != http.StatusOK {
		var zero T
		return zero
	}
	return apitest.Decode[T](t, resp)
}

func TestNothingSetUpAnswersNotConnected(t *testing.T) {
	t.Parallel()
	env := start(t, nil, nil)
	n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines", http.StatusOK)
	if n.Connected || len(n.Headlines) != 0 {
		t.Fatalf("news: %+v", n)
	}
	q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=AAPL", http.StatusOK)
	if q.Connected || len(q.Quotes) != 0 {
		t.Fatalf("stocks: %+v", q)
	}
}

func TestTheSampleWorksOnceSeededSettingsAreSet(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/modules/basics/settings",
		map[string]any{"settings": map[string]any{"sample": true, "stockSymbols": []string{"aapl", "VTI"}}}), http.StatusOK)
	n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?count=3", http.StatusOK)
	if !n.Connected || len(n.Headlines) != 3 || n.Headlines[0].PublishedAt == "" {
		t.Fatalf("news: %+v", n)
	}
	q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes", http.StatusOK)
	if !q.Connected || len(q.Quotes) != 2 || q.Quotes[0].Symbol != "AAPL" || q.Quotes[0].Change != 2.86 || q.Quotes[0].ChangePercent != 1.2 {
		t.Fatalf("stocks: %+v", q)
	}
}

func TestAnAnswerIsCachedAndKeptWhileTheProviderIsDown(t *testing.T) {
	t.Parallel()
	p := &stand{}
	env := start(t, []source.News{p}, []source.Quotes{p})
	for range 3 {
		n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=local&count=2", http.StatusOK)
		if !n.Connected || n.Source != "local" || len(n.Headlines) != 2 || n.Headlines[0].Title != "One local" || n.Stale {
			t.Fatalf("news: %+v", n)
		}
	}
	if got := p.calls.Load(); got != 1 {
		t.Fatalf("the provider was asked %d times for three screens, want 1", got)
	}
	// Another feed is another read.
	get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=world", http.StatusOK)
	if got := p.calls.Load(); got != 2 {
		t.Fatalf("%d calls, want 2", got)
	}

	p.fail.Store(true)
	env.Clock.Advance(time.Hour)
	n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=local&count=2", http.StatusOK)
	if !n.Stale || len(n.Headlines) != 2 {
		t.Fatalf("down: %+v", n)
	}
	// Nothing kept for a feed never read: the failure shows.
	get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=never", http.StatusBadGateway)
}

func TestSymbolsAreCleanedAndChecked(t *testing.T) {
	t.Parallel()
	p := &stand{}
	env := start(t, nil, []source.Quotes{p})
	q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols="+url.QueryEscape(" aapl, VTI,aapl,ZZZ"), http.StatusOK)
	if len(q.Quotes) != 2 || q.Quotes[0].Symbol != "AAPL" || q.Quotes[1].Symbol != "VTI" || q.Quotes[0].Change != 10 || q.Quotes[0].ChangePercent != 10 {
		t.Fatalf("quotes: %+v", q)
	}
	get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols="+url.QueryEscape("AAPL;DROP"), http.StatusUnprocessableEntity)
	get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=A,B,C,D,E,F,G,H,I,J,K,L,M", http.StatusUnprocessableEntity)
	// With none given and none set, the tile is connected and empty.
	if q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes", http.StatusOK); !q.Connected || len(q.Quotes) != 0 {
		t.Fatalf("empty: %+v", q)
	}
}

func TestSwitchingToTheSampleDoesNotServeTheOldProvidersAnswer(t *testing.T) {
	t.Parallel()
	p := &stand{}
	env := start(t, []source.News{p}, []source.Quotes{p})
	n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=local&count=1", http.StatusOK)
	if n.Headlines[0].Title != "One local" {
		t.Fatalf("news: %+v", n)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/modules/basics/settings",
		map[string]any{"settings": map[string]any{"sample": true}}), http.StatusOK)
	n = get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines?source=local&count=1", http.StatusOK)
	if n.Headlines[0].Title == "One local" {
		t.Fatalf("the old provider's answer was served: %+v", n)
	}
}

func TestQuotesAreCachedPerSymbol(t *testing.T) {
	t.Parallel()
	p := &stand{}
	env := start(t, nil, []source.Quotes{p})
	get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=AAPL,VTI", http.StatusOK)
	get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=VTI,AAPL", http.StatusOK)
	if got := p.calls.Load(); got != 1 {
		t.Fatalf("%d calls, want 1", got)
	}
	q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=AAPL,KO", http.StatusOK)
	if got := p.calls.Load(); got != 2 || len(q.Quotes) != 2 {
		t.Fatalf("%d calls, %+v", got, q)
	}
}

// The built providers, with the outside systems stood in for by servers the
// test runs: a feed, then a rate limit, and the last good answers stay.
func TestTheBuiltProvidersReadAndKeepTheLastAnswer(t *testing.T) {
	t.Parallel()
	var limited atomic.Bool
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limited.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if strings.Contains(r.URL.Path, "/chart/") {
			_, _ = w.Write([]byte(`{"chart":{"result":[{"meta":{"shortName":"Apple","regularMarketPrice":110,"chartPreviousClose":100},"indicators":{"quote":[{"close":[100,null,110]}]}}],"error":null}}`))
			return
		}
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><item><title>Hello</title><pubDate>Tue, 22 Dec 2026 09:00:00 +0000</pubDate></item></channel></rss>`))
	}))
	t.Cleanup(fake.Close)
	env := moduletest.New(t,
		apitest.WithOutside("https://feeds.npr.org", fake.URL),
		apitest.WithOutside("https://query1.finance.yahoo.com/v8", fake.URL))
	// moduletest.New builds the whole app, so the default service is the one under test.
	n := get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines", http.StatusOK)
	if !n.Connected || len(n.Headlines) != 1 || n.Headlines[0].Title != "Hello" || n.Stale {
		t.Fatalf("news: %+v", n)
	}
	q := get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=AAPL", http.StatusOK)
	if !q.Connected || len(q.Quotes) != 1 || q.Quotes[0].Price != 110 || q.Quotes[0].Name != "Apple" {
		t.Fatalf("stocks: %+v", q)
	}
	limited.Store(true)
	env.Clock.Advance(time.Hour)
	n = get[wire.NewsHeadlines](t, env, "/api/v1/news/headlines", http.StatusOK)
	q = get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=AAPL", http.StatusOK)
	if !n.Stale || len(n.Headlines) != 1 || !q.Stale || len(q.Quotes) != 1 {
		t.Fatalf("after a 429 the last answers should stay: %+v %+v", n, q)
	}
	// Never asked for before, and the source is limiting: an error, no blank tile.
	get[wire.StockQuotes](t, env, "/api/v1/stocks/quotes?symbols=MSFT", http.StatusBadGateway)
}
