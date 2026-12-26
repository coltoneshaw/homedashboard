package outside

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// PublicOnly is a copy of the client for a system whose address was handed
// to the server by somebody else's program, as a phone hands over where its
// notices go: it never goes through a proxy, never follows a redirect, and
// dials only a public address, so such an address cannot be used to reach
// what runs inside the house.
//
// A call one of the client's routes matched is the one exception: it goes to
// a stand-in, which listens on this machine. Only Runtime.Reroute gives a
// client routes.
func (c *Client) PublicOnly() *Client {
	checked := &net.Dialer{Timeout: defaultTimeout, Control: publicOnly}
	standIn := &net.Dialer{Timeout: defaultTimeout}
	return &Client{
		http: &http.Client{
			Timeout: defaultTimeout,
			Transport: &http.Transport{
				Proxy: nil,
				DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
					if isRouted(ctx) {
						return standIn.DialContext(ctx, network, address)
					}
					return checked.DialContext(ctx, network, address)
				},
				ForceAttemptHTTP2:   true,
				TLSHandshakeTimeout: defaultTimeout,
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		userAgent: c.userAgent,
		routes:    c.routes,
	}
}

// errNotPublic is a dial to an address that is not on the open internet.
var errNotPublic = errors.New("outside: refusing an address that is not public")

// notPublic are the ranges that netip counts as global unicast and that
// still lead somewhere other than the open internet.
var notPublic = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // shared carrier space
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), // benchmark networks
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),        // IPv4 written as IPv6, the old way
	netip.MustParsePrefix("64:ff9b::/96"), // IPv4 inside IPv6 (NAT64)
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"), // Teredo
	netip.MustParsePrefix("2002::/16"), // 6to4
	netip.MustParsePrefix("fec0::/10"), // site local
}

// publicOnly lets a dial through only to a public address. It runs on the
// address being dialed, after the name is looked up, so a name cannot point
// it inside.
func publicOnly(_, address string, _ syscall.RawConn) error {
	got, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %w", errNotPublic, err)
	}
	addr := got.Addr().WithZone("").Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return errNotPublic
	}
	for _, inside := range notPublic {
		if inside.Contains(addr) {
			return errNotPublic
		}
	}
	return nil
}

type routedKey struct{}

// withRouted marks a call one of the client's routes sent to a stand-in.
func withRouted(ctx context.Context) context.Context {
	return context.WithValue(ctx, routedKey{}, true)
}

func isRouted(ctx context.Context) bool {
	on, _ := ctx.Value(routedKey{}).(bool)
	return on
}
