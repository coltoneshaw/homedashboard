package kit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// socketKey is where an operation upgraded to a websocket keeps whether its
// route is there at all.
const socketKey = "socket"

// Open says whether a socket's route is there at all just now.
type Open func(ctx context.Context) (bool, error)

// Socket marks a GET that is upgraded to a websocket (docs/house-link.md
// sections 1 and 2). Before anyone is looked up, the platform answers 404
// when its module is off or open says no, so a house that never chose it
// shows no route; then 400 when its address has a query string, empty or
// not, and 403 when it carries a cookie or an Origin: a socket is for a
// client that is not a browser, and the only way in is a bearer token in a
// header.
func Socket(open Open) func(*huma.Operation) {
	return func(o *huma.Operation) { o.Metadata[socketKey] = open }
}

// IsSocket reports whether an operation was marked Socket.
func IsSocket(o *huma.Operation) bool {
	_, marked := SocketOpen(o)
	return marked
}

// SocketOpen returns what says whether a Socket operation's route is there,
// and false for any other operation.
func SocketOpen(o *huma.Operation) (Open, bool) {
	if o == nil {
		return nil, false
	}
	open, marked := o.Metadata[socketKey].(Open)
	return open, marked && open != nil
}

// ErrNotSocket is Upgrade on an operation not marked Socket.
var ErrNotSocket = errors.New("kit: upgrade of an operation not marked Socket")

// Upgrade takes a request to a Socket operation over as a websocket, from
// the Body of the handler's huma.StreamResponse, after the handler has said
// yes. Compression is off, set here and not left to a default, so a small
// frame can never inflate past a read limit (section 12). The Origin check is
// the platform's and was done before the handler ran. On an error the answer
// has been written and there is no connection.
func Upgrade(ctx huma.Context) (*websocket.Conn, error) {
	if !IsSocket(ctx.Operation()) {
		return nil, ErrNotSocket
	}
	r, w := humago.Unwrap(ctx)
	// The server's read and write deadlines are for a request; a socket
	// outlives both and keeps itself alive with its own heartbeat. Not every
	// writer has deadlines (a test recorder has none).
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})
	_ = rc.SetWriteDeadline(time.Time{})
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		CompressionMode: websocket.CompressionDisabled,
		// The platform already refused any request with an Origin.
		InsecureSkipVerify: true,
	})
	if err != nil {
		return nil, fmt.Errorf("kit: upgrade: %w", err)
	}
	return c, nil
}
