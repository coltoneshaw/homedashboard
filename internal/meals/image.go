package meals

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A recipe's picture. Mealie names it by a short token that changes when the
// picture is replaced; the sync keeps that token on the recipe and the screen
// asks by it (photoUrl). The bytes are fetched on the first ask, from the
// configured Mealie only, at a path built from our own stored source id, and
// kept in meal_recipe_images. Mealie sends WebP (min-original.webp, about 600
// pixels wide); a JPEG is taken as well. What the bytes are is decided by their
// first bytes alone, never by what Mealie says they are or by the file name.
const (
	imageForever = "private, max-age=31536000, immutable"
	// imageCache is for a copy that may be out of date.
	imageCache = "private, max-age=60"
	// maxImage is the most bytes of one picture that are kept.
	maxImage = 2 << 20
	// imageRetry is how long Mealie is left alone after a picture failed.
	imageRetry = 10 * time.Minute
	// maxFailedImages is the most failures remembered; the oldest goes.
	maxFailedImages = 512
)

var (
	// imageTokenOK is what a token may be: Mealie's are letters and digits.
	imageTokenOK = regexp.MustCompile(`^[A-Za-z0-9_-]{0,64}$`)
	// mealieID is the id of a recipe in Mealie, which is a UUID. Only one of
	// this shape is put in a path.
	mealieID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// imageTokenOf is Mealie's picture token cleaned: "" when there is none, when
// Mealie says so in words, or when it is not a plain token.
func imageTokenOf(p *string) string {
	if p == nil {
		return ""
	}
	t := strings.TrimSpace(*p)
	switch strings.ToLower(t) {
	case "", "none", "null", "unknown":
		return ""
	}
	if t == "" || !imageTokenOK.MatchString(t) {
		return ""
	}
	return t
}

// keptImage is one row of meal_recipe_images.
type keptImage struct {
	Token       string
	ContentType string
	Bytes       []byte
	FetchedAt   time.Time
}

// The two sizes a picture is kept in, each from one of Mealie's own: card is
// min-original (about 600 pixels wide), full is original. Mealie also has
// tiny-original, which is not used. Nothing is resized here.
var imageFiles = map[string]string{"card": "min-original.webp", "full": "original.webp"}

func getImage(ctx context.Context, q store.Querier, recipeID int64, size string) (keptImage, error) {
	return store.QueryOne(ctx, q, "get recipe image", func(r store.Row) (keptImage, error) {
		var k keptImage
		err := r.Scan(&k.Token, &k.ContentType, &k.Bytes, &k.FetchedAt)
		return k, err
	}, `SELECT token, content_type, bytes, fetched_at FROM meal_recipe_images WHERE recipe_id = $1 AND size = $2`, recipeID, size)
}

// putImage keeps a picture, replacing the one before it.
func putImage(ctx context.Context, q store.Querier, recipeID int64, size string, k *keptImage) error {
	return store.Exec(ctx, q, "put recipe image", `
		INSERT INTO meal_recipe_images (recipe_id, size, token, content_type, bytes, fetched_at)
		VALUES ($1, $6, $2, $3, $4, $5)
		ON CONFLICT (recipe_id, size) DO UPDATE
		SET token = EXCLUDED.token, content_type = EXCLUDED.content_type, bytes = EXCLUDED.bytes, fetched_at = EXCLUDED.fetched_at`,
		recipeID, k.Token, k.ContentType, k.Bytes, k.FetchedAt, size)
}

// dropOtherImage removes a recipe's kept picture when the recipe has none any
// more. A replaced picture stays until the new one is fetched, so a screen
// has something to show while Mealie cannot be asked.
func dropOtherImage(ctx context.Context, q store.Querier, recipeID int64, token string) error {
	if token != "" {
		return nil
	}
	return store.Exec(ctx, q, "drop old recipe image", `DELETE FROM meal_recipe_images WHERE recipe_id = $1`, recipeID)
}

// imageKind says what bytes are by their first bytes: "image/jpeg", "image/webp"
// or "" for anything else. A WebP is RIFF, a size, then WEBP.
func imageKind(raw []byte) string {
	switch {
	case bytes.HasPrefix(raw, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case len(raw) >= 12 && bytes.Equal(raw[:4], []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}

type imageInput struct {
	ID          int64  `path:"id" minimum:"1" doc:"The recipe's id."`
	Size        string `query:"size" enum:"card,full" default:"card" doc:"card is the smaller picture, full the larger."`
	IfNoneMatch string `header:"If-None-Match" doc:"The ETag the screen already has."`
}

type imageOutput struct {
	Status       int
	ContentType  string `header:"Content-Type"`
	ETag         string `header:"ETag"`
	CacheControl string `header:"Cache-Control"`
	NoSniff      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) registerImageRoute(api huma.API) {
	op := kit.Op("get-meal-recipe-image", http.MethodGet, "/meals/recipes/{id}/image", "A recipe's picture", "Meals", auth.CapWall,
		kit.Describe("The recipe's picture, a JPEG or a WebP, kept from Mealie on the first ask. Whoever may read the recipe may read it. "+
			"404 for a recipe that is unknown, archived or has no picture, the same answer for each. size is card or full. "+
			"No other query is read: ?v= (the recipe's photoUrl carries it) is only so a new picture is a new address. A picture that Mealie cannot be asked for "+
			"is answered from the copy kept."))
	op.Responses = map[string]*huma.Response{
		"200": {Description: "The picture", Content: map[string]*huma.MediaType{
			"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			"image/webp": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		}},
		"304": {Description: "The screen's copy is current"},
	}
	huma.Register(api, op, s.image)
}

// image serves a recipe's picture. The recipe must be one a reader may read
// (not archived) and have a picture by the sync's reckoning.
func (s *Service) image(ctx context.Context, in *imageInput) (*imageOutput, error) {
	notFound := fmt.Errorf("meals: recipe %d image: %w", in.ID, store.ErrNotFound)
	r, err := getRecipe(ctx, s.deps.DB, in.ID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.deps.Log, notFound)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("meals: recipe %d image: %w", in.ID, err))
	}
	if r.ImageToken == "" || r.SourceID == nil {
		return nil, kit.Fail(ctx, s.deps.Log, notFound)
	}
	kept, err := s.sizeImage(ctx, &r, in.Size)
	served := in.Size
	if errors.Is(err, store.ErrNotFound) && in.Size == "full" {
		// Full is the best size held: when Mealie's original is too big, not
		// a WebP or JPEG, or not there, it is the card.
		served = "card"
		kept, err = s.sizeImage(ctx, &r, served)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// The address carries the token, so a copy under the current one may be
	// kept for good; an older one, served while Mealie is out of reach, is not.
	cache := imageCache
	if kept.Token == r.ImageToken && served == in.Size {
		cache = imageForever
	}
	etag := imageETag(in.ID, served, kept.Token)
	if etagMatches(in.IfNoneMatch, etag) {
		return &imageOutput{Status: http.StatusNotModified, ETag: etag, CacheControl: cache}, nil
	}
	return &imageOutput{
		Status: http.StatusOK, ContentType: kept.ContentType, ETag: etag, CacheControl: cache,
		NoSniff: "nosniff", Body: kept.Bytes,
	}, nil
}

// sizeImage is the kept picture of one size for the recipe, fetched when none
// is kept or the one kept is under an older token. When Mealie cannot be asked
// the older copy is answered, and with none, store.ErrNotFound.
func (s *Service) sizeImage(ctx context.Context, r *recipe, size string) (keptImage, error) {
	notFound := fmt.Errorf("meals: recipe %d image: %w", r.ID, store.ErrNotFound)
	kept, err := getImage(ctx, s.deps.DB, r.ID, size)
	have := err == nil
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return keptImage{}, fmt.Errorf("meals: recipe %d image: %w", r.ID, err)
	}
	if have && kept.Token == r.ImageToken {
		return kept, nil
	}
	got, err := s.loadImage(ctx, r, size)
	switch {
	case err == nil:
		return got, nil
	case ctx.Err() != nil:
		return keptImage{}, fmt.Errorf("meals: recipe %d image: %w", r.ID, ctx.Err())
	case !have:
		return keptImage{}, notFound
	}
	return kept, nil
}

// loadImage fetches and keeps a recipe's picture. Two asks at once make one
// call to Mealie, and one that failed is not tried again for ten minutes.
func (s *Service) loadImage(ctx context.Context, r *recipe, size string) (keptImage, error) {
	key := imageAsk{r.ID, r.ImageToken, size}
	for range 3 {
		if s.imageFailedRecently(key) {
			return keptImage{}, fmt.Errorf("meals: recipe %d image failed a moment ago: %w", r.ID, outside.ErrUnreachable)
		}
		s.mu.Lock()
		if wait, busy := s.loading[key]; busy {
			s.mu.Unlock()
			select {
			case <-wait:
			case <-ctx.Done():
				return keptImage{}, fmt.Errorf("meals: recipe %d image: %w", r.ID, ctx.Err())
			}
			if k, err := getImage(ctx, s.deps.DB, r.ID, size); err == nil && k.Token == r.ImageToken {
				return k, nil
			}
			continue
		}
		done := make(chan struct{})
		s.loading[key] = done
		s.mu.Unlock()

		k, err := s.readOrFetchHeld(ctx, r, size, key, done)
		if err != nil && ctx.Err() == nil {
			kit.Log(ctx, s.deps.Log).Warn("meals: could not read a recipe picture from mealie", "recipe", r.ID, "error", err)
			s.imageFailed(key)
		}
		return k, err
	}
	return keptImage{}, fmt.Errorf("meals: recipe %d image: %w", r.ID, outside.ErrUnreachable)
}

// readOrFetchHeld reads the picture from the store, or fetches it from Mealie
// when the store does not have this token. The caller holds key in s.loading
// under done; the hold is released in a defer, so a panic in the fetch cannot
// leave the next ask waiting on it forever.
func (s *Service) readOrFetchHeld(ctx context.Context, r *recipe, size string, key imageAsk, done chan struct{}) (keptImage, error) {
	defer func() {
		s.mu.Lock()
		delete(s.loading, key)
		s.mu.Unlock()
		close(done)
	}()
	// A read that finished while this one was on its way has kept it.
	k, err := getImage(ctx, s.deps.DB, r.ID, size)
	if err != nil || k.Token != r.ImageToken {
		k, err = s.fetchImage(ctx, r, size)
	}
	return k, err
}

func (s *Service) fetchImage(ctx context.Context, r *recipe, size string) (keptImage, error) {
	conn, err := kit.Connect(ctx, s.deps, MealieKey)
	if err != nil {
		return keptImage{}, fmt.Errorf("meals: connect to mealie: %w", err)
	}
	root, err := mealieBase(conn)
	if err != nil {
		return keptImage{}, err
	}
	// The path is made from our own stored id, once it has the shape of
	// one; nothing Mealie said in an answer is put in it.
	if !mealieID.MatchString(*r.SourceID) {
		return keptImage{}, fmt.Errorf("meals: a source id that is not a mealie id: %w", outside.ErrUnreachable)
	}
	call := mealieCall(conn, root, "/media/recipes/"+url.PathEscape(*r.SourceID)+"/images/"+imageFiles[size])
	call.Header = http.Header{"Accept": {"image/webp, image/jpeg"}}
	raw, err := conn.Bytes(ctx, call)
	if err != nil {
		return keptImage{}, fmt.Errorf("meals: fetch recipe image: %w", refused(err))
	}
	kind := imageKind(raw)
	if len(raw) == 0 || len(raw) > maxImage || kind == "" {
		return keptImage{}, fmt.Errorf("meals: mealie sent a picture that is not a JPEG or WebP of at most 2 MiB: %w", outside.ErrUnreachable)
	}
	k := keptImage{Token: r.ImageToken, ContentType: kind, Bytes: raw, FetchedAt: s.deps.Clock.Now()}
	if err := putImage(ctx, s.deps.DB, r.ID, size, &k); err != nil {
		return keptImage{}, fmt.Errorf("meals: keep recipe image: %w", err)
	}
	return k, nil
}

// imageAsk is what a failure is remembered by: a recipe's picture as named by
// its token, so a new picture is tried at once.
type imageAsk struct {
	recipe int64
	token  string
	size   string
}

func (s *Service) imageFailedRecently(a imageAsk) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.failed[a]
	return ok && s.deps.Clock.Now().Sub(at) < imageRetry
}

func (s *Service) imageFailed(a imageAsk) {
	now := s.deps.Clock.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, have := s.failed[a]; !have && len(s.failed) >= maxFailedImages {
		var oldest imageAsk
		var oldestAt time.Time
		first := true
		for k, at := range s.failed {
			if first || at.Before(oldestAt) {
				oldest, oldestAt, first = k, at, false
			}
		}
		delete(s.failed, oldest)
	}
	s.failed[a] = now
}

// imageETag names one kept picture: the recipe and the token it was fetched under.
func imageETag(id int64, size, token string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%s@%s", id, size, token)))
	return `"` + hex.EncodeToString(sum[:])[:20] + `"`
}

// etagMatches reports whether an If-None-Match header names the etag: one of a
// list, weak or strong, or `*`.
func etagMatches(header, etag string) bool {
	for _, each := range strings.Split(header, ",") {
		each = strings.TrimPrefix(strings.TrimSpace(each), "W/")
		if each == "*" || each == etag {
			return true
		}
	}
	return false
}

// photoURL is where a recipe's card picture is asked for, "" for a recipe with
// none. The token is in it, so a new picture is a new address.
func photoURL(recipeID *int64, token string) string { return photoOf(recipeID, token, "card") }

// photoOf is photoURL for one size.
func photoOf(recipeID *int64, token, size string) string {
	if recipeID == nil || token == "" {
		return ""
	}
	return fmt.Sprintf("/api/v1/meals/recipes/%d/image?size=%s&v=%s", *recipeID, size, token)
}
