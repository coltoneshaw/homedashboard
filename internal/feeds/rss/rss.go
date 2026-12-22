// Package rss reads news headlines from public RSS 2.0 and Atom feeds, behind
// source.News.
//
// A tile names a feed by id. The id is looked up in the short list shipped
// here and never becomes an address: a caller cannot make the server fetch a
// URL of their choosing. An id that is not in the list reads the default.
package rss

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/feeds/source"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// Key is the integration's key.
const Key = "news_headlines"

// Feed is one feed a parent can pick.
type Feed struct {
	// ID is what a tile's settings keep.
	ID string
	// Label is what a parent reads.
	Label string
	// URL is the fixed address it is read from.
	URL string
}

// Feeds is the shipped list. The first is the default.
var Feeds = []Feed{
	{ID: "npr-top", Label: "NPR top stories", URL: "https://feeds.npr.org/1001/rss.xml"},
	{ID: "bbc-top", Label: "BBC top stories", URL: "https://feeds.bbci.co.uk/news/rss.xml"},
	{ID: "bbc-world", Label: "BBC world news", URL: "https://feeds.bbci.co.uk/news/world/rss.xml"},
	{ID: "pbs-newshour", Label: "PBS NewsHour", URL: "https://www.pbs.org/newshour/feeds/rss/headlines"},
}

const (
	maxTitle = 200
	maxTopic = 40
)

// Provider is the RSS and Atom reader.
type Provider struct{ feeds []Feed }

// New is the provider over the shipped list.
func New() *Provider { return &Provider{feeds: Feeds} }

// NewWith is the provider over a list of its own; the first is the default.
// Tests point it at a server they run.
func NewWith(feeds []Feed) *Provider { return &Provider{feeds: feeds} }

// Integration offers the feeds in Admin. There is nothing to type or keep
// secret: the feeds are public.
func (p *Provider) Integration() (home.Integration, bool) {
	return home.Integration{
		Key:    Key,
		Name:   "News headlines",
		Detail: "Public news feeds. A parent picks which one a news tile reads, in the tile's settings.",
	}, true
}

// Check reads the default feed.
func (p *Provider) Check(ctx context.Context, conn *outside.Conn) error {
	_, err := p.Headlines(ctx, conn, "", 1)
	return err
}

func (p *Provider) find(id string) Feed {
	for _, f := range p.feeds {
		if f.ID == id {
			return f
		}
	}
	return p.feeds[0]
}

// Headlines reads one feed, newest first.
func (p *Provider) Headlines(ctx context.Context, conn *outside.Conn, feed string, limit int) ([]source.Headline, error) {
	f := p.find(feed)
	raw, err := conn.Bytes(ctx, outside.Call{
		URL:    f.URL,
		Header: http.Header{"Accept": {"application/rss+xml, application/atom+xml, application/xml;q=0.9, text/xml;q=0.8"}},
	})
	if err != nil {
		return nil, err
	}
	all, err := parse(raw)
	if err != nil {
		return nil, fmt.Errorf("rss: %s: %w", f.ID, err)
	}
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	return all, nil
}

type document struct {
	XMLName xml.Name
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
	Entries []atomEntry `xml:"entry"`
}

type rssItem struct {
	Title      string   `xml:"title"`
	PubDate    string   `xml:"pubDate"`
	Categories []string `xml:"category"`
}

type atomEntry struct {
	Title      string `xml:"title"`
	Published  string `xml:"published"`
	Updated    string `xml:"updated"`
	Categories []struct {
		Term  string `xml:"term,attr"`
		Label string `xml:"label,attr"`
	} `xml:"category"`
}

// parse reads RSS 2.0 or Atom. Anything else is an error, so an HTML error
// page is never taken for an empty feed.
func parse(raw []byte) ([]source.Headline, error) {
	var doc document
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("not a feed: %w", outside.ErrUnreachable)
	}
	var out []source.Headline
	switch doc.XMLName.Local {
	case "rss", "RDF":
		for _, it := range doc.Channel.Items {
			h := source.Headline{Title: tidy(it.Title, maxTitle), At: when(it.PubDate)}
			if len(it.Categories) > 0 {
				h.Topic = tidy(it.Categories[0], maxTopic)
			}
			out = append(out, h)
		}
	case "feed":
		for _, e := range doc.Entries {
			at := when(e.Published)
			if at.IsZero() {
				at = when(e.Updated)
			}
			h := source.Headline{Title: tidy(e.Title, maxTitle), At: at}
			if len(e.Categories) > 0 {
				c := e.Categories[0]
				h.Topic = tidy(cmpFirst(c.Label, c.Term), maxTopic)
			}
			out = append(out, h)
		}
	default:
		return nil, fmt.Errorf("not a feed: %w", outside.ErrUnreachable)
	}
	kept := out[:0]
	for _, h := range out {
		if h.Title != "" {
			kept = append(kept, h)
		}
	}
	// Dated stories first, newest first; the feed's own order breaks ties and
	// places the undated.
	sort.SliceStable(kept, func(i, j int) bool {
		a, b := kept[i].At, kept[j].At
		if a.IsZero() != b.IsZero() {
			return !a.IsZero()
		}
		return a.After(b)
	})
	return kept, nil
}

func cmpFirst(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// tidy makes a feed's words one line of at most most characters.
func tidy(s string, most int) string {
	return outside.Clip(strings.Join(strings.Fields(s), " "), most)
}

var layouts = []string{
	time.RFC1123Z, time.RFC1123, time.RFC3339, time.RFC3339Nano,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "2006-01-02T15:04:05",
}

func when(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
