package rss_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/feeds/rss"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

func serve(t *testing.T, files map[string]string, status int) (*rss.Provider, *outside.Conn, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		raw, err := os.ReadFile("testdata/" + files[r.URL.Path])
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(srv.Close)
	p := rss.NewWith([]rss.Feed{
		{ID: "one", Label: "One", URL: srv.URL + "/one"},
		{ID: "atom", Label: "Atom", URL: srv.URL + "/atom"},
	})
	return p, outside.NewConn(rss.Key, nil, outside.Secrets{}, outside.NewClient("test")), &hits
}

func TestRSSIsReadNewestFirst(t *testing.T) {
	t.Parallel()
	p, conn, _ := serve(t, map[string]string{"/one": "rss2.xml"}, 0)
	got, err := p.Headlines(context.Background(), conn, "one", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d headlines, want 3 (the empty title is dropped): %+v", len(got), got)
	}
	want := []string{"Newest story", "Older story split over lines", "No date story"}
	for i, w := range want {
		if got[i].Title != w {
			t.Errorf("headline %d = %q, want %q", i, got[i].Title, w)
		}
	}
	if got[0].Topic != "Politics" || got[0].At.IsZero() {
		t.Errorf("newest = %+v, want topic Politics and a time", got[0])
	}
	if !got[2].At.IsZero() {
		t.Error("an undated story was given a time")
	}
	limited, _ := p.Headlines(context.Background(), conn, "one", 1)
	if len(limited) != 1 {
		t.Errorf("limit 1 gave %d", len(limited))
	}
}

func TestAtomIsRead(t *testing.T) {
	t.Parallel()
	p, conn, _ := serve(t, map[string]string{"/atom": "atom.xml"}, 0)
	got, err := p.Headlines(context.Background(), conn, "atom", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Title != "Atom newer" || got[0].Topic != "schools" || got[1].Topic != "Town" {
		t.Fatalf("got %+v", got)
	}
	if !got[0].At.Equal(time.Date(2026, 12, 22, 8, 0, 0, 0, time.UTC)) {
		t.Errorf("published should win over updated: %v", got[0].At)
	}
}

func TestAFeedIdIsNeverAnAddress(t *testing.T) {
	t.Parallel()
	p, conn, hits := serve(t, map[string]string{"/one": "rss2.xml"}, 0)
	for _, id := range []string{"http://127.0.0.1:1/x", "../../etc/passwd", "", "unknown"} {
		got, err := p.Headlines(context.Background(), conn, id, 10)
		if err != nil || len(got) == 0 {
			t.Fatalf("id %q: %v %v, want the default feed", id, got, err)
		}
	}
	if hits.Load() != 4 {
		t.Errorf("%d calls, want 4 to the default feed", hits.Load())
	}
}

func TestBadAnswersFail(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		files  map[string]string
		status int
	}{
		{"malformed xml", map[string]string{"/one": "malformed.xml"}, 0},
		{"html", map[string]string{"/one": "html.xml"}, 0},
		{"a rate limit", nil, http.StatusTooManyRequests},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p, conn, _ := serve(t, tc.files, tc.status)
			if _, err := p.Headlines(context.Background(), conn, "one", 5); !errors.Is(err, outside.ErrUnreachable) {
				t.Errorf("err = %v, want unreachable", err)
			}
		})
	}
}

func TestASlowFeedTimesOut(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	t.Cleanup(srv.Close)
	p := rss.NewWith([]rss.Feed{{ID: "one", URL: srv.URL}})
	conn := outside.NewConn(rss.Key, nil, outside.Secrets{}, outside.NewClient("test"))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := p.Headlines(ctx, conn, "one", 5); !errors.Is(err, outside.ErrUnreachable) {
		t.Errorf("err = %v, want unreachable", err)
	}
}

func TestTheShippedFeedsAreFixedHTTPSAddresses(t *testing.T) {
	t.Parallel()
	if len(rss.Feeds) == 0 {
		t.Fatal("no feeds")
	}
	for _, f := range rss.Feeds {
		if len(f.URL) < 9 || f.URL[:8] != "https://" || f.ID == "" || f.Label == "" {
			t.Errorf("feed %+v", f)
		}
	}
}
