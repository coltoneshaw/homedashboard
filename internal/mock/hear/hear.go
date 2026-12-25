// Package hear is a stand-in for the in-house hearing service, a whisper.cpp
// server: POST /inference takes a WAV as the multipart field "file" and
// answers {"text": "..."}, and GET /health answers when it is up. It hears
// one fixed sentence whatever it is sent, so Talk can be tried with no model.
package hear

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"sync"
	"time"
)

// Sentence is what the stand-in hears unless told otherwise.
const Sentence = "add milk and eggs to the grocery list"

// SampleRate is the only rate Talk sends: 16 kHz, mono, 16-bit.
const SampleRate = 16000

// maxUpload is the most the stand-in reads of one request.
const maxUpload = 1 << 20

// WAV is a 16 kHz mono 16-bit recording of the given length, a steady note
// of the given loudness (0 is silence).
func WAV(length time.Duration, loudness int16) []byte {
	n := uint32(length.Seconds() * SampleRate)
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, 36+2*n)
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(SampleRate), uint32(SampleRate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, 2*n)
	for i := range n {
		_ = binary.Write(&b, binary.LittleEndian, int16(float64(loudness)*math.Sin(2*math.Pi*440*float64(i)/SampleRate)))
	}
	return b.Bytes()
}

// Mock is the stand-in. Its zero state hears Sentence.
type Mock struct {
	mux *http.ServeMux

	mu      sync.Mutex
	down    bool
	saying  string
	refusal string
	calls   int
	last    []byte
}

// New is the stand-in as cmd/mock serves it.
func New(_ func() time.Time) http.Handler { return NewMock() }

// NewMock builds a stand-in that hears Sentence.
func NewMock() *Mock {
	m := &Mock{mux: http.NewServeMux(), saying: Sentence}
	m.mux.HandleFunc("POST /inference", m.inference)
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

// SetSaying changes what the stand-in hears.
func (m *Mock) SetSaying(text string) { m.mu.Lock(); m.saying = text; m.mu.Unlock() }

// SetRefusal makes /inference answer 500 with this body, as a failing
// engine may, quoting what it was sent. Empty sets it back.
func (m *Mock) SetRefusal(body string) { m.mu.Lock(); m.refusal = body; m.mu.Unlock() }

// Calls is how many recordings it has been sent.
func (m *Mock) Calls() int { m.mu.Lock(); defer m.mu.Unlock(); return m.calls }

// Last is the last recording it was sent, as the file field carried it.
func (m *Mock) Last() []byte { m.mu.Lock(); defer m.mu.Unlock(); return m.last }

func (m *Mock) isDown() bool { m.mu.Lock(); defer m.mu.Unlock(); return m.down }

func (m *Mock) inference(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "no file", http.StatusBadRequest)
		return
	}
	audio, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "unreadable", http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	m.calls++
	m.last = audio
	down, saying, refusal := m.down, m.saying, m.refusal
	m.mu.Unlock()
	switch {
	case down:
		w.WriteHeader(http.StatusServiceUnavailable)
	case refusal != "":
		http.Error(w, refusal, http.StatusInternalServerError)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": saying})
	}
}
