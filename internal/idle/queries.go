package idle

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The module's own tables, idle_immich_albums and idle_immich_photos, and
// every query on them (docs/sql.md). They hold what the Immich sync read.

// keptAlbum is the album the last sync looked for.
type keptAlbum struct {
	Found    bool
	AlbumID  string
	Name     string
	SyncedAt time.Time
}

const keptAlbumColumns = `found, album_id, name, synced_at`

func scanKeptAlbum(row store.Row) (keptAlbum, error) {
	var a keptAlbum
	err := row.Scan(&a.Found, &a.AlbumID, &a.Name, &a.SyncedAt)
	return a, err
}

// getKeptAlbum is store.ErrNotFound until a sync has finished once.
func getKeptAlbum(ctx context.Context, q store.Querier) (keptAlbum, error) {
	return store.QueryOne(ctx, q, "read kept immich album", scanKeptAlbum,
		`SELECT `+keptAlbumColumns+` FROM idle_immich_albums WHERE id = 1`)
}

func setKeptAlbum(ctx context.Context, q store.Querier, a keptAlbum) error {
	return store.Exec(ctx, q, "keep immich album", `
		INSERT INTO idle_immich_albums (id, found, album_id, name, synced_at) VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET found = EXCLUDED.found, album_id = EXCLUDED.album_id,
			name = EXCLUDED.name, synced_at = EXCLUDED.synced_at`,
		a.Found, a.AlbumID, a.Name, a.SyncedAt)
}

// keptPhoto is one picture of the album as the sync read it.
type keptPhoto struct {
	AssetID       string
	SortOrder     int
	Width, Height int
	Color         string
	Version       string
	// Focused says FocusX and FocusY are set: the center of the largest face
	// as fractions of the picture, 0 to 1. FocusRead says Immich was asked
	// for this version of the picture, whatever it answered.
	Focused        bool
	FocusX, FocusY float64
	FocusRead      bool
}

const keptPhotoColumns = `asset_id, sort_order, width, height, color, version, focus_x, focus_y, focus_read`

func scanKeptPhoto(row store.Row) (keptPhoto, error) {
	var p keptPhoto
	var x, y *float64
	if err := row.Scan(&p.AssetID, &p.SortOrder, &p.Width, &p.Height, &p.Color, &p.Version, &x, &y, &p.FocusRead); err != nil {
		return p, err
	}
	if x != nil && y != nil {
		p.Focused, p.FocusX, p.FocusY = true, *x, *y
	}
	return p, nil
}

// listKeptPhotos returns the album's photos in its own order.
func listKeptPhotos(ctx context.Context, q store.Querier) ([]keptPhoto, error) {
	return store.QueryAll(ctx, q, "list kept immich photos", scanKeptPhoto,
		`SELECT `+keptPhotoColumns+` FROM idle_immich_photos ORDER BY sort_order, asset_id`)
}

func deleteKeptPhotos(ctx context.Context, q store.Querier) error {
	return store.Exec(ctx, q, "clear kept immich photos", `DELETE FROM idle_immich_photos`)
}

func addKeptPhoto(ctx context.Context, q store.Querier, p keptPhoto) error {
	var x, y *float64
	if p.Focused {
		x, y = &p.FocusX, &p.FocusY
	}
	return store.Exec(ctx, q, "keep immich photo", `
		INSERT INTO idle_immich_photos (`+keptPhotoColumns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		p.AssetID, p.SortOrder, p.Width, p.Height, p.Color, p.Version, x, y, p.FocusRead)
}
