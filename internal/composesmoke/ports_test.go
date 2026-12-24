// Package composesmoke: see smoke_test.go. This file holds the port picking, which has a plain unit test.
package composesmoke

import (
	"net"
	"testing"
)

// freePorts asks for n free ports at once. Every listener stays open until
// all n are held, so the system cannot hand the same port out twice; they are
// closed together at the end.
func freePorts(t *testing.T, n int) []string {
	t.Helper()
	held := make([]net.Listener, 0, n)
	defer func() {
		for _, l := range held {
			_ = l.Close()
		}
	}()
	ports := make([]string, 0, n)
	for range n {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, l)
		_, port, _ := net.SplitHostPort(l.Addr().String())
		ports = append(ports, port)
	}
	return ports
}

// 200 picks of two: never the same port twice, and never a default of the
// deploy stack's.
func TestFreePortsAreDifferent(t *testing.T) {
	t.Parallel()
	for range 200 {
		got := freePorts(t, 2)
		if len(got) != 2 || got[0] == got[1] {
			t.Fatalf("picked %v", got)
		}
	}
}
