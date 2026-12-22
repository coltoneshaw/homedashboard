package feeds

import (
	"context"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/feeds/source"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// sample is the built-in provider for both seams: fixed headlines and
// prices, so the tiles work on the seed and before a source is set up. It
// is chosen by Settings.Sample and has no integration.
type sample struct{ clock clock.Clock }

func (sample) Integration() (home.Integration, bool) { return home.Integration{}, false }

func (sample) Check(context.Context, *outside.Conn) error { return nil }

var sampleHeadlines = []struct {
	title, topic string
	ago          time.Duration
}{
	{"Council confirms new library hours from January", "Town", 12 * time.Minute},
	{"Heavy snow expected across the region by evening", "Weather", 40 * time.Minute},
	{"School term dates for next year are announced", "Schools", time.Hour},
	{"Bus routes changed while the bridge is repaired", "Travel", 2 * time.Hour},
	{"Young inventors win the county science fair", "Schools", 3 * time.Hour},
	{"Farmers market moves indoors for the winter", "Town", 5 * time.Hour},
}

func (p sample) Headlines(_ context.Context, _ *outside.Conn, _ string, limit int) ([]source.Headline, error) {
	now := p.clock.Now()
	out := make([]source.Headline, 0, len(sampleHeadlines))
	for _, h := range sampleHeadlines[:min(limit, len(sampleHeadlines))] {
		out = append(out, source.Headline{Title: h.title, Topic: h.topic, At: now.Add(-h.ago)})
	}
	return out, nil
}

var sampleQuotes = []source.Quote{
	{Symbol: "AAPL", Name: "Apple", Price: 241.30, Previous: 238.44, Low: 237.9, High: 242.1, Line: []float64{4, 5, 4, 6, 7, 6, 8, 9}},
	{Symbol: "MSFT", Name: "Microsoft", Price: 438.15, Previous: 439.92, Low: 436.2, High: 441.0, Line: []float64{8, 7, 8, 6, 6, 5, 5, 4}},
	{Symbol: "VTI", Name: "Total market fund", Price: 289.02, Previous: 287.01, Low: 286.8, High: 289.4, Line: []float64{3, 4, 4, 5, 5, 6, 7, 7}},
	{Symbol: "TSLA", Name: "Tesla", Price: 412.60, Previous: 421.45, Low: 410.9, High: 423.0, Line: []float64{9, 8, 7, 7, 5, 5, 4, 3}},
	{Symbol: "KO", Name: "Coca-Cola", Price: 62.18, Previous: 62.12, Low: 61.9, High: 62.4, Line: []float64{5, 5, 6, 5, 5, 6, 6, 6}},
	{Symbol: "NVDA", Name: "Nvidia", Price: 134.77, Previous: 130.85, Low: 131.0, High: 135.2, Line: []float64{2, 3, 3, 5, 6, 8, 8, 9}},
}

func (sample) Quotes(_ context.Context, _ *outside.Conn, symbols []string) ([]source.Quote, error) {
	out := make([]source.Quote, 0, len(symbols))
	for _, sym := range symbols {
		if i := slices.IndexFunc(sampleQuotes, func(q source.Quote) bool { return q.Symbol == sym }); i >= 0 {
			out = append(out, sampleQuotes[i])
		}
	}
	return out, nil
}
