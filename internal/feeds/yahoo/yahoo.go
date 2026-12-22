// Package yahoo reads stock prices from Yahoo's public chart endpoint, behind
// source.Quotes. It needs no key. It is the one place Yahoo is named, so
// swapping the source is swapping this client.
//
// A symbol comes from a tile and is untrusted: it is escaped as one path
// segment of the fixed host and nothing else of the address is built from it.
package yahoo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/feeds/source"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// Key is the integration's key.
const Key = "stock_prices"

// Base is the fixed address symbols are read under.
const Base = "https://query1.finance.yahoo.com/v8/finance/chart/"

// Provider is the Yahoo reader.
type Provider struct{ base string }

// New is the provider.
func New() *Provider { return &Provider{base: Base} }

// NewAt reads under another address. Tests point it at a server they run.
func NewAt(base string) *Provider { return &Provider{base: base} }

// Integration offers it in Admin; there is nothing to type or keep secret.
func (*Provider) Integration() (home.Integration, bool) {
	return home.Integration{
		Key:    Key,
		Name:   "Stock prices",
		Detail: "Prices for the symbols on a stocks tile. Only symbols on a board are asked for.",
	}, true
}

// Check asks nothing: the only symbols this client may ask for are those on
// a board, so there is no symbol of its own to try. Whether it answers shows
// on the tile and in the log of the reads the tile makes.
func (*Provider) Check(context.Context, *outside.Conn) error { return nil }

type chartAnswer struct {
	Chart struct {
		Result []struct {
			Meta struct {
				ShortName      string  `json:"shortName"`
				LongName       string  `json:"longName"`
				Price          float64 `json:"regularMarketPrice"`
				ChartPrevClose float64 `json:"chartPreviousClose"`
				PrevClose      float64 `json:"previousClose"`
				DayLow         float64 `json:"regularMarketDayLow"`
				DayHigh        float64 `json:"regularMarketDayHigh"`
			} `json:"meta"`
			Indicators struct {
				Quote []struct {
					Close []*float64 `json:"close"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	} `json:"chart"`
}

var errUnknown = errors.New("yahoo: unknown symbol")

// Quotes asks for each symbol, one call each, in order. A symbol Yahoo does
// not know is left out. Any other failure (a rate limit, an outage, an
// answer that is not a chart) fails the read, so the cache can show the last
// good answer; a rate limit also stops the calls that were still to come.
func (p *Provider) Quotes(ctx context.Context, conn *outside.Conn, symbols []string) ([]source.Quote, error) {
	out := make([]source.Quote, 0, len(symbols))
	for _, sym := range symbols {
		q, err := p.one(ctx, conn, sym)
		if errors.Is(err, errUnknown) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, nil
}

func (p *Provider) one(ctx context.Context, conn *outside.Conn, sym string) (source.Quote, error) {
	q := url.Values{"range": {"1d"}, "interval": {"5m"}}
	var got chartAnswer
	err := conn.JSON(ctx, outside.Call{URL: p.base + url.PathEscape(sym) + "?" + q.Encode(), Header: http.Header{}}, &got)
	if outside.StatusOf(err) == http.StatusNotFound {
		return source.Quote{}, errUnknown
	}
	if err != nil {
		return source.Quote{}, err
	}
	if e := got.Chart.Error; e != nil {
		if strings.EqualFold(e.Code, "Not Found") {
			return source.Quote{}, errUnknown
		}
		return source.Quote{}, fmt.Errorf("yahoo: %s: chart error: %w", sym, outside.ErrUnreachable)
	}
	if len(got.Chart.Result) == 0 {
		return source.Quote{}, errUnknown
	}
	r := got.Chart.Result[0]
	if r.Meta.Price <= 0 {
		return source.Quote{}, fmt.Errorf("yahoo: %s: no price: %w", sym, outside.ErrUnreachable)
	}
	var line []float64
	if len(r.Indicators.Quote) > 0 {
		for _, c := range r.Indicators.Quote[0].Close {
			if c != nil {
				line = append(line, *c)
			}
		}
	}
	prev := r.Meta.ChartPrevClose
	if prev <= 0 {
		prev = r.Meta.PrevClose
	}
	if prev <= 0 {
		prev = r.Meta.Price
	}
	low, high := r.Meta.DayLow, r.Meta.DayHigh
	if low <= 0 || high <= 0 {
		low, high = r.Meta.Price, r.Meta.Price
		for _, v := range line {
			low, high = min(low, v), max(high, v)
		}
	}
	name := strings.TrimSpace(r.Meta.ShortName)
	if name == "" {
		name = strings.TrimSpace(r.Meta.LongName)
	}
	if name == "" {
		name = sym
	}
	return source.Quote{
		Symbol: sym, Name: outside.Clip(name, 60), Price: r.Meta.Price, Previous: prev,
		Low: low, High: high, Line: line,
	}, nil
}
