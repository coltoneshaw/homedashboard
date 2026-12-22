// Package source is the two outside feeds the wall shows beside the
// household's own things, as the seams each provider is read through: news
// headlines and stock prices.
//
// A provider declares how it is reached (an integration: its key, secrets
// and settings) and answers in this package's shapes. Nothing of a
// provider's own (its XML, its JSON, its names for things) leaves its
// package, and no screen is told which provider answered: a news tile never
// shows a provider's name or logo.
package source

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// What a caller sends is not to be trusted. The feed id and the symbols come
// from a tile's query, whoever is signed in can set them, and a provider
// must treat them as plain text: encode them as query values or path
// segments of a fixed host, and never build a host, a scheme or a path of
// its own from them.

// Headline is one story.
type Headline struct {
	// Title is the story's own headline.
	Title string
	// Topic is a word or two for what it is about; "" when the feed has none.
	Topic string
	// At is when it was published; zero when the feed does not say.
	At time.Time
}

// News is a provider of headlines. A provider that needs nothing from the
// outside (the sample) is handed a nil conn.
type News interface {
	// Integration is the provider as Admin offers it. A provider with
	// nothing to set up is not offered, and returns ok false.
	Integration() (home.Integration, bool)
	// Check asks the provider the cheapest thing that proves it answers.
	Check(ctx context.Context, conn *outside.Conn) error
	// Headlines are the newest stories of one feed, newest first. feed is
	// the id a parent picked in the tile's settings; "" is the provider's
	// default. At most limit are wanted.
	Headlines(ctx context.Context, conn *outside.Conn, feed string, limit int) ([]Headline, error)
}

// Quote is one symbol's price today. Prices are dollars.
type Quote struct {
	Symbol string
	// Name is what the symbol is called: "Apple".
	Name  string
	Price float64
	// Previous is yesterday's close.
	Previous float64
	// Low and High are today's range.
	Low, High float64
	// Line is today's price at intervals, oldest first; it may be empty.
	Line []float64
}

// Quotes is a provider of stock prices.
type Quotes interface {
	// Integration is as News.Integration.
	Integration() (home.Integration, bool)
	// Check is as News.Check.
	Check(ctx context.Context, conn *outside.Conn) error
	// Quotes answers for each symbol it knows, in the order asked. A symbol
	// it does not know is left out, not an error.
	Quotes(ctx context.Context, conn *outside.Conn, symbols []string) ([]Quote, error)
}
