package movies

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// keepAsk records an ask: who asked and when, and what Seerr said of the
// request, so the film shows at once as waiting or coming and the next Sync
// confirms it. by is 0 for a bare wall. It is separate from filing so an ask
// can be kept before it is filed.
func keepAsk(ctx context.Context, db *store.DB, film, by, requestID int64, state, status string, at time.Time) error {
	return db.InTx(ctx, func(tx store.Tx) error {
		var who, req *int64
		if by != 0 {
			who = &by
		}
		if requestID > 0 {
			req = &requestID
		}
		if err := store.Exec(ctx, tx, "keep movie ask", `
INSERT INTO movie_asks (tmdb_key, person_id, asked_at, seerr_request) VALUES ($1, $2, $3, $4)
ON CONFLICT (tmdb_key) DO UPDATE SET person_id = EXCLUDED.person_id, asked_at = EXCLUDED.asked_at,
    seerr_request = EXCLUDED.seerr_request`, film, who, at, req); err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "shift mirrored movie films", `UPDATE movie_seerr_films SET position = position + 1`); err != nil {
			return err
		}
		return store.Exec(ctx, tx, "keep asked movie film", `
INSERT INTO movie_seerr_films (tmdb_key, state, seerr_status, asked_by_name, position, seerr_request) VALUES ($1, $2, $3, NULL, 0, $4)
ON CONFLICT (tmdb_key) DO UPDATE SET state = EXCLUDED.state, seerr_status = EXCLUDED.seerr_status,
    asked_by_name = NULL, asked_seerr_user = NULL, position = 0, seerr_request = EXCLUDED.seerr_request`, film, state, status, req)
	})
}

// waitingIDs are the films the last Sync said wait for an answer.
func waitingIDs(ctx context.Context, q store.Querier) ([]int64, error) {
	return store.QueryAll(ctx, q, "list waiting movie requests", store.Value[int64],
		`SELECT tmdb_key FROM movie_seerr_films WHERE state = 'waiting' ORDER BY tmdb_key`)
}
