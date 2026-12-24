package house

import (
	"log/slog"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// zeroDeps is a service with a clock and nothing else: a call that reaches
// for the database or the outside system fails, which is what a test of a
// failing fetch wants.
func zeroDeps() home.Deps {
	return home.Deps{Clock: clock.Fixed(time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)), Log: slog.New(slog.DiscardHandler)}
}
