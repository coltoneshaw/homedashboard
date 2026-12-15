package outside

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

// maxTraced is the most calls one trace keeps. A sync that pages through a
// long calendar makes more; the count of the rest is kept, not the calls.
const maxTraced = 60

// Made is one call that was made to an outside system: where it went and
// how it was answered. It never holds a query, a header or a body, which
// are where a credential travels.
type Made struct {
	Method, Host, Path string
	// Status is the answer's status, 0 when there was none.
	Status int
	Took   time.Duration
	// Note is the system's own reason when it refused or failed, cut short.
	Note string
}

// Trace collects the calls made under one context, for the log.
type Trace struct {
	mu      sync.Mutex
	made    []Made
	dropped int
}

type traceKey struct{}

// Traced returns a context under which every call the client makes is
// collected, and the trace they are collected in.
func Traced(ctx context.Context) (context.Context, *Trace) {
	t := &Trace{}
	return context.WithValue(ctx, traceKey{}, t), t
}

// Made returns the calls so far, in order, and how many more were made than
// were kept.
func (t *Trace) Made() (made []Made, dropped int) {
	if t == nil {
		return nil, 0
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]Made(nil), t.made...), t.dropped
}

func record(ctx context.Context, m Made) {
	t, ok := ctx.Value(traceKey{}).(*Trace)
	if !ok {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.made) >= maxTraced {
		t.dropped++
		return
	}
	t.made = append(t.made, m)
}

// reasonIn finds the reason an outside system gave for refusing, in the
// shapes the common ones use, and cuts it short. Anything that repeats a
// secret that was sent is dropped whole.
func reasonIn(raw []byte, sent ...Secret) string {
	var body struct {
		Error            json.RawMessage `json:"error"`
		ErrorDescription string          `json:"error_description"`
		Message          string          `json:"message"`
	}
	if json.Unmarshal(raw, &body) != nil {
		return ""
	}
	reason := body.ErrorDescription
	if reason == "" {
		reason = body.Message
	}
	var nested struct {
		Message string `json:"message"`
		Detail  string `json:"detail"`
		Status  string `json:"status"`
	}
	var plain string
	switch {
	case json.Unmarshal(body.Error, &nested) == nil && nested.Message+nested.Detail+nested.Status != "":
		for _, part := range []string{nested.Status, nested.Message, nested.Detail} {
			if part != "" && !strings.Contains(reason, part) {
				reason = strings.TrimSpace(reason + " " + part)
			}
		}
	case json.Unmarshal(body.Error, &plain) == nil && plain != "":
		reason = strings.TrimSpace(plain + " " + reason)
	}
	for _, secret := range sent {
		if secret.IsSet() && strings.Contains(reason, secret.Reveal()) {
			return ""
		}
	}
	return Clip(strings.Join(strings.Fields(reason), " "), 240)
}
