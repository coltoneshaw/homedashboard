// Package read is a stand-in for the in-house reader, a llama.cpp server:
// POST /v1/chat/completions takes the instruction and one sentence and
// answers what it found as JSON in the first choice's message, and GET
// /health answers when it is up. It answers by word, so Talk can be tried
// with no model: "milk" is a grocery, "remind" a to-do, "gibberish" is not
// understood, "slow" waits until the caller gives up and "cut" stops half
// way through its answer. Its answers are in the reader's compact form:
// {"i":[["g","milk"]]} or {"r":"not_understood"}.
package read

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// maxBody is the most the stand-in reads of one request.
const maxBody = 1 << 16

// Slow is how long a "slow" sentence waits unless the caller gives up first.
const Slow = time.Minute

// Mock is the stand-in. Its zero state answers by word.
type Mock struct {
	mux *http.ServeMux

	mu        sync.Mutex
	down      bool
	answer    string
	calls     int
	primes    int
	last      Request
	lastPrime Request
	// primeFor is how long a re-prime takes, unless the caller gives up first.
	primeFor time.Duration
	// primeFails makes each re-prime be refused once it has taken primeFor.
	primeFails bool
}

// Request is the part of a call the stand-in keeps, for a test to read.
type Request struct {
	System      string  `json:"-"`
	User        string  `json:"-"`
	MaxTokens   int     `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
	CachePrompt bool    `json:"cache_prompt"`
	Grammar     string  `json:"grammar"`
	Slot        *int    `json:"id_slot"`
	Messages    []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
}

// New is the stand-in as cmd/mock serves it.
func New(_ func() time.Time) http.Handler { return NewMock() }

// NewMock builds a stand-in that answers by word.
func NewMock() *Mock {
	m := &Mock{mux: http.NewServeMux()}
	m.mux.HandleFunc("POST /v1/chat/completions", m.complete)
	m.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		if m.isDown() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	return m
}

// ServeHTTP serves the stand-in's paths.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

// SetDown makes every call answer 503 until it is set back.
func (m *Mock) SetDown(down bool) { m.mu.Lock(); m.down = down; m.mu.Unlock() }

// SetAnswer makes every sentence get this message content as it is. Empty
// sets it back to answering by word.
func (m *Mock) SetAnswer(content string) { m.mu.Lock(); m.answer = content; m.mu.Unlock() }

// SetPrimeFor makes each re-prime take this long, unless the caller gives
// up first.
func (m *Mock) SetPrimeFor(d time.Duration) { m.mu.Lock(); m.primeFor = d; m.mu.Unlock() }

// SetPrimeFails makes each re-prime be refused, after it has taken as long as
// SetPrimeFor says.
func (m *Mock) SetPrimeFails(fails bool) { m.mu.Lock(); m.primeFails = fails; m.mu.Unlock() }

// Calls is how many sentences it has been sent, not counting re-primes.
func (m *Mock) Calls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.calls }

// Primes is how many calls asked for one token: the instruction alone, kept warm.
func (m *Mock) Primes() int { m.mu.Lock(); defer m.mu.Unlock(); return m.primes }

// Last is the last sentence call it was sent.
func (m *Mock) Last() Request { m.mu.Lock(); defer m.mu.Unlock(); return m.last }

// LastPrime is the last prime the stand-in was sent.
func (m *Mock) LastPrime() Request { m.mu.Lock(); defer m.mu.Unlock(); return m.lastPrime }

func (m *Mock) isDown() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.down }

func (m *Mock) complete(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	raw, err := io.ReadAll(r.Body)
	var req Request
	if err != nil || json.Unmarshal(raw, &req) != nil {
		http.Error(w, "unreadable", http.StatusBadRequest)
		return
	}
	for _, msg := range req.Messages {
		switch msg.Role {
		case "system":
			req.System = msg.Content
		case "user":
			req.User = msg.Content
		}
	}
	m.mu.Lock()
	prime := req.MaxTokens == 1
	if prime {
		m.primes++
		m.lastPrime = req
	} else {
		m.calls++
		m.last = req
	}
	down, answer, primeFor, primeFails := m.down, m.answer, m.primeFor, m.primeFails
	m.mu.Unlock()
	if down {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if prime {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(primeFor):
		}
		if primeFails {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		reply(w, "", "length")
		return
	}
	if answer != "" {
		reply(w, answer, "stop")
		return
	}
	words := strings.ToLower(req.User)
	switch {
	case strings.Contains(words, "slow"):
		select {
		case <-r.Context().Done():
		case <-time.After(Slow):
		}
		reply(w, `{"r":"not_understood"}`, "stop")
	case strings.Contains(words, "cut"):
		reply(w, `{"i":[["g","mi`, "length")
	case strings.Contains(words, "gibberish"):
		reply(w, `{"r":"not_understood"}`, "stop")
	case strings.Contains(words, "remind"):
		reply(w, remind(req.User), "stop")
	case strings.Contains(words, "milk"):
		reply(w, `{"i":[["g","milk"]]}`, "stop")
	default:
		reply(w, `{"r":"not_understood"}`, "stop")
	}
}

// placeholder is a person as the reader is sent them.
var placeholder = regexp.MustCompile(`\bP\d+\b`)

// remind answers "remind P1 to take out the trash" as a to-do for P1, or
// for the speaker when no one is named.
func remind(sentence string) string {
	person := "speaker"
	if p := placeholder.FindString(sentence); p != "" {
		person = p
	}
	title := sentence
	if _, after, ok := strings.Cut(sentence, " to "); ok {
		title = after
	}
	b, _ := json.Marshal(map[string]any{"i": [][]string{{"t", title, person}}})
	return string(b)
}

func reply(w http.ResponseWriter, content, finish string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []map[string]any{{"index": 0, "finish_reason": finish, "message": map[string]string{"role": "assistant", "content": content}}},
	})
}
