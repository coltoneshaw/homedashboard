package wire

// NewsHeadline is one story on the news tile. No provider is named.
type NewsHeadline struct {
	Title string `json:"title"`
	// Topic is a word or two for what it is about; left out when unknown.
	Topic string `json:"topic,omitempty"`
	// PublishedAt is when it came out, RFC 3339; left out when the source
	// does not say.
	PublishedAt string `json:"publishedAt,omitempty" format:"date-time"`
}

// NewsHeadlines is the answer from GET /api/v1/news/headlines.
type NewsHeadlines struct {
	// Connected is false when no news source is set up yet: Headlines is
	// then empty and the tile says so. It is true with no headlines when
	// the source has nothing new.
	Connected bool `json:"connected"`
	// Source is the feed that was read: the one asked for, or the default.
	Source    string         `json:"source"`
	Headlines []NewsHeadline `json:"headlines"`
	// UpdatedAt is when the provider was last read, RFC 3339; left out when
	// it has not been.
	UpdatedAt string `json:"updatedAt,omitempty" format:"date-time"`
	// Stale is true when the provider did not answer and these are the last
	// that did.
	Stale bool `json:"stale"`
}

// StockQuote is one symbol on the stocks tile. Prices are dollars: that is
// a market price, not household money (FIN-2 does not apply).
type StockQuote struct {
	Symbol string  `json:"symbol"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
	// Change is the move since yesterday's close, in dollars, and
	// ChangePercent the same as a percentage of it.
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	Previous      float64 `json:"previous"`
	Low           float64 `json:"low"`
	High          float64 `json:"high"`
	// Line is today's price at intervals, oldest first; empty when the
	// source gave no points.
	Line []float64 `json:"line"`
}

// StockQuotes is the answer from GET /api/v1/stocks/quotes.
type StockQuotes struct {
	// Connected is false when no price source is set up yet.
	Connected bool `json:"connected"`
	// Quotes are in the order the symbols were asked. A symbol the source
	// does not know is left out.
	Quotes    []StockQuote `json:"quotes"`
	UpdatedAt string       `json:"updatedAt,omitempty" format:"date-time"`
	Stale     bool         `json:"stale"`
}
