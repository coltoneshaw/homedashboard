// Package feeds is the news headlines and the stock prices on the wall: two
// outside feeds read through the seams in internal/feeds/source.
//
// The service is the module's backend for both tiles. It picks the
// provider that is set up (or the built-in sample the seed turns on), asks
// it only when its cache is old, keeps the last answer to show while the
// provider is down, and answers "not connected" when nothing is set up. A
// tile's own choices (which feed, which symbols) arrive as query
// parameters; the module's settings hold the defaults for a tile that sends
// none.
package feeds

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/feeds/source"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Module is the module the settings are kept under: the tiles a parent
// fills in.
const Module = "basics"

const (
	// newsFresh and quotesFresh are how long an answer is reused before the
	// provider is asked again. Headlines move slowly; prices a little less.
	newsFresh   = 10 * time.Minute
	quotesFresh = time.Minute
	// headlinesKept is how many a read keeps; a tile asks for fewer.
	headlinesKept = 20
	// headlinesDefault is how many a tile that does not say gets.
	headlinesDefault = 6
	maxSymbols       = 12
	maxFeed          = 64
)

var symbolPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9.\-^=]{0,11}$`)

// Settings are what a parent sets for the two tiles, over these defaults.
type Settings struct {
	// Sample says to answer from the built-in sample, for the seed and for
	// trying the tiles before a source is set up.
	Sample bool `json:"sample"`
	// NewsFeed is the feed a news tile reads when it does not say.
	NewsFeed string `json:"newsFeed"`
	// StockSymbols are the symbols a stocks tile shows when it does not say.
	StockSymbols []string `json:"stockSymbols"`
}

// Valid drops what cannot be used, so one bad value never stops a tile.
func (s Settings) Valid() Settings {
	if len(s.NewsFeed) > maxFeed {
		s.NewsFeed = ""
	}
	symbols, err := cleanSymbols(s.StockSymbols)
	if err != nil {
		symbols = nil
	}
	s.StockSymbols = symbols
	return s
}

// Service is the news and stocks backend.
type Service struct {
	deps   home.Deps
	news   []source.News
	quotes []source.Quotes
	sample sample

	newsCache   cache[[]source.Headline]
	quotesCache cache[[]source.Quote]
}

// New builds the service over the providers there are. None is built yet:
// the tiles answer "not connected" until one is, or the sample is on.
func New(deps home.Deps) *Service { return NewWith(deps, nil, nil) }

// NewWith builds it over the given providers.
func NewWith(deps home.Deps, news []source.News, quotes []source.Quotes) *Service {
	return &Service{deps: deps, news: news, quotes: quotes, sample: sample{clock: deps.Clock}}
}

// Integrations declares each provider that needs setting up.
func (s *Service) Integrations() []home.Integration {
	var out []home.Integration
	for _, p := range s.news {
		if i, ok := p.Integration(); ok {
			i.Check = p.Check
			out = append(out, i)
		}
	}
	for _, p := range s.quotes {
		if i, ok := p.Integration(); ok {
			i.Check = p.Check
			out = append(out, i)
		}
	}
	return out
}

// Seed turns the sample on so both tiles work on the seed.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	if err := env.DB.ModuleSettingsSet(ctx, Module, []byte(`{"sample":true,"newsFeed":"","stockSymbols":["AAPL","MSFT","VTI","TSLA","KO","NVDA"]}`)); err != nil {
		return fmt.Errorf("feeds: seed: %w", err)
	}
	return nil
}

// Routes registers the two reads.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-news-headlines", http.MethodGet, "/news/headlines",
		"Headlines for the news tile", "News", auth.CapWall,
		kit.Describe("The newest headlines of the feed the tile names, or the module's default. Answers "+
			"connected false, and no headlines, when no news source is set up. Reads are cached for ten "+
			"minutes, and the last answer is sent (stale true) while the source is down. No provider is named.")), s.getHeadlines)
	huma.Register(api, kit.Op("get-stock-quotes", http.MethodGet, "/stocks/quotes",
		"Prices for the stocks tile", "Stocks", auth.CapWall,
		kit.Describe("Today's price, change and line for each symbol the tile names (comma separated), or "+
			"the module's default symbols. Answers connected false when no price source is set up. Cached for "+
			"a minute, and the last answer is sent (stale true) while the source is down.")), s.getQuotes)
}

type headlinesInput struct {
	Source string `query:"source" maxLength:"64" doc:"The feed to read; left out, the module's default."`
	Count  int    `query:"count" minimum:"0" maximum:"20" doc:"How many headlines; left out or 0, six."`
}

type headlinesOutput struct{ Body wire.NewsHeadlines }

func (s *Service) getHeadlines(ctx context.Context, in *headlinesInput) (*headlinesOutput, error) {
	set, err := kit.Settings(ctx, s.deps.DB, Module, Settings{})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	feed := strings.TrimSpace(in.Source)
	if feed == "" {
		feed = set.NewsFeed
	}
	count := in.Count
	if count == 0 {
		count = headlinesDefault
	}
	out := wire.NewsHeadlines{Source: feed, Headlines: []wire.NewsHeadline{}}
	p, conn, err := s.pickNews(ctx, set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if p == nil {
		return &headlinesOutput{Body: out}, nil
	}
	out.Connected = true
	got, at, stale, err := s.newsCache.get(ctx, s.deps.Clock.Now(), newsFresh, feed, func(ctx context.Context) ([]source.Headline, error) {
		return p.Headlines(ctx, conn, feed, headlinesKept)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out.Stale = stale
	if !at.IsZero() {
		out.UpdatedAt = at.UTC().Format(time.RFC3339)
	}
	for _, h := range got[:min(count, len(got))] {
		w := wire.NewsHeadline{Title: h.Title, Topic: h.Topic}
		if !h.At.IsZero() {
			w.PublishedAt = h.At.UTC().Format(time.RFC3339)
		}
		out.Headlines = append(out.Headlines, w)
	}
	return &headlinesOutput{Body: out}, nil
}

type quotesInput struct {
	Symbols string `query:"symbols" maxLength:"200" doc:"Comma separated symbols, such as AAPL,VTI; left out, the module's default."`
}

type quotesOutput struct{ Body wire.StockQuotes }

func (s *Service) getQuotes(ctx context.Context, in *quotesInput) (*quotesOutput, error) {
	set, err := kit.Settings(ctx, s.deps.DB, Module, Settings{})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	symbols := set.StockSymbols
	if strings.TrimSpace(in.Symbols) != "" {
		symbols, err = cleanSymbols(strings.Split(in.Symbols, ","))
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	out := wire.StockQuotes{Quotes: []wire.StockQuote{}}
	p, conn, err := s.pickQuotes(ctx, set)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if p == nil {
		return &quotesOutput{Body: out}, nil
	}
	out.Connected = true
	if len(symbols) == 0 {
		return &quotesOutput{Body: out}, nil
	}
	key := strings.Join(symbols, ",")
	got, at, stale, err := s.quotesCache.get(ctx, s.deps.Clock.Now(), quotesFresh, key, func(ctx context.Context) ([]source.Quote, error) {
		return p.Quotes(ctx, conn, symbols)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out.Stale = stale
	if !at.IsZero() {
		out.UpdatedAt = at.UTC().Format(time.RFC3339)
	}
	for i := range got {
		q := &got[i]
		change := q.Price - q.Previous
		pct := 0.0
		if q.Previous != 0 {
			pct = change / q.Previous * 100
		}
		line := q.Line
		if line == nil {
			line = []float64{}
		}
		out.Quotes = append(out.Quotes, wire.StockQuote{
			Symbol: q.Symbol, Name: q.Name, Price: q.Price, Change: round(change, 2), ChangePercent: round(pct, 1),
			Previous: q.Previous, Low: q.Low, High: q.High, Line: line,
		})
	}
	return &quotesOutput{Body: out}, nil
}

// cleanSymbols upper-cases, trims and de-duplicates, and refuses what is
// not a ticker or is too many.
func cleanSymbols(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	for _, raw := range in {
		sym := strings.ToUpper(strings.TrimSpace(raw))
		if sym == "" || slices.Contains(out, sym) {
			continue
		}
		if !symbolPattern.MatchString(sym) {
			return nil, kit.Invalid("A symbol is letters and numbers, such as AAPL or BRK.B.")
		}
		out = append(out, sym)
	}
	if len(out) > maxSymbols {
		return nil, kit.Invalid(fmt.Sprintf("Ask for at most %d symbols.", maxSymbols))
	}
	return out, nil
}

func round(v float64, places int) float64 {
	p := 1.0
	for range places {
		p *= 10
	}
	if v < 0 {
		return float64(int(v*p-0.5)) / p
	}
	return float64(int(v*p+0.5)) / p
}

// pickNews finds the provider to ask: the sample when it is on, else the
// first that is set up. nil when none is.
func (s *Service) pickNews(ctx context.Context, set Settings) (source.News, *outside.Conn, error) {
	if set.Sample {
		return s.sample, nil, nil
	}
	for _, p := range s.news {
		i, ok := p.Integration()
		if !ok {
			return p, nil, nil
		}
		conn, err := kit.Connect(ctx, s.deps, i.Key)
		if errors.Is(err, outside.ErrNotConfigured) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		return p, conn, nil
	}
	return nil, nil, nil
}

func (s *Service) pickQuotes(ctx context.Context, set Settings) (source.Quotes, *outside.Conn, error) {
	if set.Sample {
		return s.sample, nil, nil
	}
	for _, p := range s.quotes {
		i, ok := p.Integration()
		if !ok {
			return p, nil, nil
		}
		conn, err := kit.Connect(ctx, s.deps, i.Key)
		if errors.Is(err, outside.ErrNotConfigured) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		return p, conn, nil
	}
	return nil, nil, nil
}

// cache keeps the last good answer for each key. One read at a time per
// cache, so a wall of screens asking at once makes one call to the provider.
type cache[T any] struct {
	mu      sync.Mutex
	entries map[string]entry[T]
}

type entry[T any] struct {
	value T
	at    time.Time
}

// get returns the cached answer when it is younger than fresh, else asks
// fetch. When fetch fails and there is an older answer, that is returned as
// stale; with none the error is.
func (c *cache[T]) get(ctx context.Context, now time.Time, fresh time.Duration, key string, fetch func(context.Context) (T, error)) (value T, at time.Time, stale bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.entries[key]; ok && now.Sub(e.at) < fresh {
		return e.value, e.at, false, nil
	}
	v, err := fetch(ctx)
	if err != nil {
		if e, ok := c.entries[key]; ok {
			return e.value, e.at, true, nil
		}
		return value, at, false, err
	}
	if c.entries == nil {
		c.entries = map[string]entry[T]{}
	}
	c.entries[key] = entry[T]{value: v, at: now}
	return v, now, false, nil
}
