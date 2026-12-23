package goals_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// TestSeriesIDOutOfRange: an id above int64 is a 422, not a 404 or a 500.
func TestSeriesIDOutOfRange(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.Date{Year: 2026, Month: 12, Day: 14})
	for _, id := range []string{"99999999999999999999", "-99999999999999999999"} {
		refused(t, w.parent(t), "/api/v1/goal-series/"+id, http.StatusUnprocessableEntity)
	}
}
