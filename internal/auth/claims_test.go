package auth_test

import (
	"net/netip"
	"regexp"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
)

func TestClientIPReadsForwardedForFromTheRight(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start, func(c *auth.Config) {
		c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("10.42.0.0/16")}
	})
	for _, tc := range []struct {
		name, remote, want string
		forwarded          []string
	}{
		{"no proxy, the peer", "203.0.113.5:4000", "203.0.113.5", []string{"198.51.100.1"}},
		{"a proxy with no header", proxyAddr, "10.42.0.7", nil},
		{"one entry", proxyAddr, "198.51.100.1", []string{"198.51.100.1"}},
		{"the client wrote a first entry", proxyAddr, "198.51.100.1", []string{"1.2.3.4, 198.51.100.1"}},
		{"a proxy chain", proxyAddr, "198.51.100.1", []string{"198.51.100.1, 10.42.0.9"}},
		{"the client wrote and a chain follows", proxyAddr, "198.51.100.1", []string{"1.2.3.4, 198.51.100.1, 10.42.0.9, 10.42.0.8"}},
		{"only proxies", proxyAddr, "10.42.0.3", []string{"10.42.0.3, 10.42.0.9"}},
		{"not an address", proxyAddr, "10.42.0.7", []string{"198.51.100.1, nonsense"}},
		{"v4 in v6", proxyAddr, "198.51.100.1", []string{"::ffff:198.51.100.1"}},
		{"two lines, the client first", proxyAddr, "198.51.100.1", []string{"1.2.3.4", "198.51.100.1"}},
		{"two lines, a spoofed first line and a chain", proxyAddr, "198.51.100.1", []string{"9.9.9.9, 8.8.8.8", "198.51.100.1, 10.42.0.9"}},
		{"two lines, only proxies", proxyAddr, "10.42.0.3", []string{"10.42.0.3", "10.42.0.9"}},
		{"two lines from an untrusted peer", "203.0.113.5:4000", "203.0.113.5", []string{"1.2.3.4", "5.6.7.8"}},
		{"v6", proxyAddr, "2001:db8::1", []string{"2001:db8::1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			header := func(name string) []string {
				if name == "X-Forwarded-For" {
					return tc.forwarded
				}
				return nil
			}
			if got := f.svc.ClientIP(tc.remote, header); got != tc.want {
				t.Fatalf("ClientIP = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBrowser(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, ua, want string }{
		{"chrome on android", "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/126.0 Mobile Safari/537.36", "Chrome on Android"},
		{"safari on iphone", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_5 like Mac OS X) AppleWebKit/605.1.15 Version/17.5 Mobile/15E148 Safari/604.1", "Safari on iOS"},
		{"firefox on linux", "Mozilla/5.0 (X11; Linux x86_64; rv:127.0) Gecko/20100101 Firefox/127.0", "Firefox on Linux"},
		{"edge on windows", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/126.0 Safari/537.36 Edg/126.0", "Edge on Windows"},
		{"chrome on a mac", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/126.0 Safari/537.36", "Chrome on macOS"},
		{"a system only", "Dalvik/2.1.0 (Linux; U; Android 9)", "A browser on Android"},
		{"nothing", "", "A browser"},
		{"curl", "curl/8.5.0", "A browser"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := auth.Browser(tc.ua); got != tc.want {
				t.Fatalf("Browser = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSameNetwork(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, a, b string
		want       bool
	}{
		{"same v4", "203.0.113.5", "203.0.113.5", true},
		{"another v4", "203.0.113.5", "203.0.113.6", false},
		{"same /64", "2001:db8:1:2::1", "2001:db8:1:2:aaaa::9", true},
		{"another /64", "2001:db8:1:2::1", "2001:db8:1:3::1", false},
		{"v4 and v6", "203.0.113.5", "2001:db8::1", false},
		{"v4 in v6 is v4", "::ffff:203.0.113.5", "203.0.113.5", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := auth.SameNetwork(netip.MustParseAddr(tc.a), netip.MustParseAddr(tc.b)); got != tc.want {
				t.Fatalf("SameNetwork = %v, want %v", got, tc.want)
			}
		})
	}
	if auth.SameNetwork(netip.Addr{}, netip.MustParseAddr("203.0.113.5")) {
		t.Fatal("an empty address is on a network")
	}
}

func TestClaimCodes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ typed, want string }{
		{"k7qm-3xpd", "K7QM3XPD"}, {"k7qm 3xpd", "K7QM3XPD"}, {" K7QM3XPD ", "K7QM3XPD"}, {"k7--qm 3x-pd", "K7QM3XPD"},
	} {
		if got := auth.NormalizeClaimCode(tc.typed); got != tc.want {
			t.Errorf("NormalizeClaimCode(%q) = %q, want %q", tc.typed, got, tc.want)
		}
	}
	if got := auth.FormatClaimCode("K7QM3XPD"); got != "K7QM-3XPD" {
		t.Errorf("FormatClaimCode = %q", got)
	}

	// What the service hands out is two groups of four from the 30 signs,
	// and no two asks give the same.
	f := newFixture(t, start)
	shape := regexp.MustCompile(`^[2-9A-HJKMNP-TV-Z]{4}-[2-9A-HJKMNP-TV-Z]{4}$`)
	seen := map[string]bool{}
	for i := range 20 {
		addr := netip.MustParseAddr("203.0.113.1").Next()
		for range i % 2 {
			addr = addr.Next()
		}
		got, err := f.svc.ClaimStart(t.Context(), netip.AddrFrom4([4]byte{203, 0, 113, byte(i)}), "Chrome on Android", "")
		if err != nil {
			t.Fatal(err)
		}
		if !shape.MatchString(got.Code) || seen[got.Code] || !strings.HasPrefix(got.Secret, "hdc_") {
			t.Fatalf("claim %d: %+v (seen %v)", i, got, seen[got.Code])
		}
		seen[got.Code] = true
	}
}

func TestSweepJobRuns(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	job := auth.SweepJob(f.db)
	if job.Name != auth.SweepJobName || job.Every != auth.SweepEvery {
		t.Fatalf("job: %+v", job)
	}
	if err := job.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
}
