// Package speech is a stand-in for the speech service (Piper's HTTP server)
// that anyone can run: GET /health, and POST /synthesize answering a short,
// soft, valid 16-bit mono WAV for any sentence. It makes no real voice and
// reads nothing it is sent, so a preview and the tests work with no engine.
// Run it with `make mock` and point the server at it with MOCK_SPEECH_URL.
package speech

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"sync"
	"time"
)

const (
	sampleRate = 22050
	// samples is the length of the answer, 0.3 seconds, and pitch its note.
	samples = sampleRate * 3 / 10
	pitch   = 440.0
)

// WAV is the audio the stand-in answers: a short quiet note, a plain complete
// RIFF file of 16-bit mono PCM with a 44-byte header and right lengths.
func WAV() []byte {
	const n = samples
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+2*n))
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(sampleRate), uint32(sampleRate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(2*n))
	for i := range n {
		// A soft note that fades out, so it is a click-free sound.
		fade := 1 - float64(i)/float64(n)
		_ = binary.Write(&b, binary.LittleEndian, int16(2000*fade*math.Sin(2*math.Pi*pitch*float64(i)/sampleRate)))
	}
	return b.Bytes()
}

// Mock is the stand-in. A test holds one to make it fail.
type Mock struct {
	mux *http.ServeMux

	mu      sync.Mutex
	failing bool
	spoken  int
	// streamed makes the answer's header say the lengths a streaming engine
	// does: unknown.
	streamed bool
	// echo makes a refusal quote the sentence back, as some engines do.
	echo bool
	// garbage makes the answer something that is not a WAV.
	garbage bool
}

// New builds the stand-in as a handler, for cmd/mock. now is unused.
func New(_ func() time.Time) http.Handler { return NewMock() }

// NewMock builds the stand-in.
func NewMock() *Mock {
	m := &Mock{mux: http.NewServeMux()}
	m.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		if m.down() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	})
	m.mux.HandleFunc("POST /synthesize", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text string `json:"text"`
		}
		decoded := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in) == nil
		if m.isEcho() && decoded {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "could not synthesize: " + in.Text})
			return
		}
		if m.down() || !decoded || in.Text == "" {
			http.Error(w, "no", http.StatusServiceUnavailable)
			return
		}
		m.mu.Lock()
		m.spoken++
		m.mu.Unlock()
		w.Header().Set("Content-Type", "audio/wav")
		out := WAV()
		if m.isGarbage() {
			out = []byte("this is not audio")
		}
		if m.isStreamed() {
			binary.LittleEndian.PutUint32(out[4:], 0xFFFFFFFF)
			binary.LittleEndian.PutUint32(out[40:], 0xFFFFFFFF)
		}
		_, _ = w.Write(out)
	})
	return m
}

// ServeHTTP serves the stand-in.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

// SetDown makes every call fail, or not.
func (m *Mock) SetDown(down bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failing = down
}

// SetStreamed makes the audio's header carry the unknown lengths a streaming
// engine writes, to hold that the server answers a file with the right ones.
func (m *Mock) SetStreamed(streamed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.streamed = streamed
}

// SetEcho makes the engine refuse with a JSON error that quotes the sentence.
func (m *Mock) SetEcho(echo bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.echo = echo
}

func (m *Mock) isEcho() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.echo
}

// SetGarbage makes the answer to a sentence something that is not a WAV.
func (m *Mock) SetGarbage(garbage bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.garbage = garbage
}

func (m *Mock) isGarbage() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.garbage
}

func (m *Mock) isStreamed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.streamed
}

// Spoken is how many sentences it has made audio for.
func (m *Mock) Spoken() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.spoken
}

func (m *Mock) down() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.failing
}
