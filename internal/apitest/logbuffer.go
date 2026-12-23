package apitest

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

// LogBuffer is where a test sends the server's log (WithLog) so it can read
// it. It is safe for concurrent use: the request logger writes its line after
// the response is sent, so the server can still be writing while the test
// reads or resets the buffer. A plain bytes.Buffer or strings.Builder there is
// a data race. A line the request logger writes may not be there yet when the
// response arrives; a test that needs one polls for it.
type LogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Write appends p; it makes LogBuffer an io.Writer for a slog handler.
func (b *LogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String is everything written since the last Reset.
func (b *LogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Bytes is a copy of everything written since the last Reset.
func (b *LogBuffer) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return bytes.Clone(b.buf.Bytes())
}

// Len is the number of bytes written since the last Reset.
func (b *LogBuffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Len()
}

// Reset empties the buffer.
func (b *LogBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

// WaitFor returns the log once ok holds for it, polling for up to five
// seconds. It is how a test reads a line the request logger writes after the
// response; on a timeout it fails the test with what the log held.
func (b *LogBuffer) WaitFor(t testing.TB, what string, ok func(log string) bool) string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if got := b.String(); ok(got) {
			return got
		} else if time.Now().After(deadline) {
			t.Fatalf("the log never held %s: %s", what, got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
