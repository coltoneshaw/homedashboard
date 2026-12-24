package speech

import (
	"context"
	"fmt"
	"net/http"

	"github.com/coltoneshaw/homedashboard/internal/outside"
)

// engine is how a speech service is spoken to. A second engine (an
// OpenAI-shaped one) is another type here and a setting that picks it; only
// Piper is built.
type engine interface {
	// name is what the cache key is made with.
	name() string
	// speak makes the audio for a sentence: a 16-bit mono PCM WAV.
	speak(ctx context.Context, conn *outside.Conn, text string) ([]byte, error)
	// health asks whether the service answers, making no sound.
	health(ctx context.Context, conn *outside.Conn) error
}

// errBadAudio is what an engine gets when it answers with something that is
// not the WAV the route promises. It carries nothing the engine sent.
var errBadAudio = fmt.Errorf("speech: the service did not send a 16-bit mono WAV: %w", outside.ErrUnreachable)

// piper is Piper's own HTTP server (`python3 -m piper.http_server`):
// POST /synthesize with {"text": ...} answers a WAV, GET /health answers
// without synthesizing.
type piper struct{}

func (piper) name() string { return "piper" }

func (piper) speak(ctx context.Context, conn *outside.Conn, text string) ([]byte, error) {
	data, err := conn.Bytes(ctx, outside.Call{
		Method: http.MethodPost, URL: conn.Setting("address") + "/synthesize",
		Header: http.Header{"Accept": {contentType}},
		// The sentence goes in the body of this call and nowhere else. An
		// engine may quote it back in a refusal, in whole or in part, so the
		// call keeps no reason: the audit row has the status and no words.
		Body:   map[string]string{"text": text},
		NoNote: true,
	})
	if err != nil {
		return nil, fmt.Errorf("speech: synthesize: %w", err)
	}
	clean, ok := cleanWAV(data)
	if !ok {
		return nil, errBadAudio
	}
	return clean, nil
}

func (piper) health(ctx context.Context, conn *outside.Conn) error {
	if _, err := conn.Bytes(ctx, outside.Call{URL: conn.Setting("address") + "/health"}); err != nil {
		return fmt.Errorf("speech: health: %w", err)
	}
	return nil
}
