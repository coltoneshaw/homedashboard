package house

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

const (
	// pictureFor is how long a camera's picture is kept in memory.
	pictureFor = 10 * time.Second
	// pictureMost is the most bytes of a picture that is passed on.
	pictureMost = 2 << 20
	noPicture   = "Home Assistant sent no picture."
	notForToken = "This is not for a token."
)

// kept is a camera's last picture and when it was taken. It is in memory
// only, one per camera the house holds.
type kept struct {
	at   time.Time
	data []byte
	kind string
	// root is the address it came from: a picture is served only to a
	// house still set up at that address.
	root string
}

type pictureInput struct {
	ThingPath
}

type pictureOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	NoSniff      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (s *Service) registerPicture(api huma.API) {
	s.registerBytes(api, kit.Op("get-house-camera-picture", http.MethodGet, "/house/cameras/{id}/snapshot", "A camera's picture", "House", auth.CapWall,
		kit.Describe("The camera's picture now, as a JPEG or PNG, fetched from Home Assistant by the server and kept for 10 seconds, "+
			"never stored. `Cache-Control: no-store`. Never answered to a service token of any scope: 403. A wall, a kid and a parent may read it, "+
			"a kid locked wall too. 404 for a camera that is not in the house or in a part the reader may not see (`house.cameras`), "+
			"and for a camera a parent picked as a vacuum's map, whoever asks: that picture is only the vacuum's map. "+
			"409 when Home Assistant is not set up, did not answer, turned the token away, or sent something that is not a picture.")),
		s.picture)
	s.registerBytes(api, kit.Op("get-house-vacuum-map", http.MethodGet, "/house/vacuums/{id}/map", "A vacuum's map", "House", auth.CapWall,
		kit.Describe("The picture of the camera a parent picked as the vacuum's map, served as a camera's picture is: a JPEG or PNG, "+
			"kept for 10 seconds, never stored, `Cache-Control: no-store`, never to a service token (403). Who may see it is the vacuum's "+
			"rule (`house.vacuum`), not the cameras'. 404 for a vacuum that is not in the house, in a part the reader may not see, "+
			"with no map picked, or whose map camera Home Assistant no longer has. 409 as for a camera's picture.")),
		s.vacuumMap)
}

// registerBytes registers a route that answers a picture's bytes.
func (s *Service) registerBytes(api huma.API, op huma.Operation, handler func(context.Context, *pictureInput) (*pictureOutput, error)) {
	// Bytes, not a JSON answer: an <img> follows it as a link.
	op.Responses = map[string]*huma.Response{
		"200": {Description: "The picture", Content: map[string]*huma.MediaType{
			"image/jpeg": {Schema: &huma.Schema{Type: "string", Format: "binary"}},
			"image/png":  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
		}},
	}
	op.Errors = []int{http.StatusForbidden, http.StatusNotFound, http.StatusConflict}
	huma.Register(api, op, handler)
}

func (s *Service) picture(ctx context.Context, in *pictureInput) (*pictureOutput, error) {
	return s.answerPicture(ctx, func(ctx context.Context) (string, error) {
		d, err := getDevice(ctx, s.deps.DB, in.ID)
		if err == nil && d.Kind != kindCamera {
			err = store.ErrNotFound
		}
		if err == nil {
			err = s.sees(ctx, &d)
		}
		if err != nil {
			return "", err
		}
		picked, err := listMaps(ctx, s.deps.DB)
		if err != nil {
			return "", err
		}
		if _, isMap := picked[d.Key]; isMap {
			return "", fmt.Errorf("house: %s is a vacuum's map: %w", d.Key, store.ErrNotFound)
		}
		return d.Key, nil
	})
}

func (s *Service) vacuumMap(ctx context.Context, in *pictureInput) (*pictureOutput, error) {
	return s.answerPicture(ctx, func(ctx context.Context) (string, error) {
		d, err := s.vacuumNamed(ctx, in.ID)
		if err == nil {
			err = s.sees(ctx, &d)
		}
		if err != nil {
			return "", err
		}
		if d.MapCamera == nil {
			return "", fmt.Errorf("house: %s has no map: %w", d.Key, store.ErrNotFound)
		}
		camera, err := getDevice(ctx, s.deps.DB, *d.MapCamera)
		if err == nil && camera.Kind != kindCamera {
			err = store.ErrNotFound
		}
		if err != nil {
			return "", err
		}
		return camera.Key, nil
	})
}

// answerPicture is the one way a picture leaves the house: never to a token,
// then whose picture it is and whether this reader may see it (find), and
// only after both the picture, kept or fetched.
func (s *Service) answerPicture(ctx context.Context, find func(context.Context) (string, error)) (*pictureOutput, error) {
	if auth.From(ctx).Kind == auth.KindService {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden(notForToken))
	}
	key, err := find(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	p, err := s.servePicture(ctx, key, s.connect)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &pictureOutput{ContentType: p.kind, CacheControl: "no-store", NoSniff: "nosniff", Body: p.data}, nil
}

const changedNow = "Home Assistant changed just now. Try again."

// servePicture is the camera's picture for a reader already checked. The
// connection is asked before the picture is, and when the house changed while
// the picture was fetched it is asked again, of the house as it is now; a
// second change in a row is a plain refusal the screen can try again, not a
// failure.
func (s *Service) servePicture(ctx context.Context, key string, connect func(context.Context) (hub, error)) (kept, error) {
	for range 2 {
		h, err := connect(ctx)
		if err != nil {
			// Not set up, or taken away: nothing kept of the house stays.
			s.forgetPictures(nil)
			return kept{}, s.refusal(ctx, err)
		}
		p, err := s.pictureOf(ctx, h, key)
		if !errors.Is(err, errPictureStale) {
			return p, err
		}
	}
	return kept{}, kit.Refuse(changedNow)
}

// flight is a fetch of one camera's picture that others may wait for.
type flight struct {
	done chan struct{}
	p    kept
	err  error
	// root is the address it asks: a reader joins it only when it asks the
	// same one.
	root string
}

var (
	// errFetchLost is what a reader waiting for a fetch gets when it did not
	// finish.
	errFetchLost = errors.New("house: camera picture: the fetch did not finish")
	// errFetchPanicked is what the reader whose fetch panicked gets: no
	// detail, because a panic's text is not for a reader.
	errFetchPanicked = errors.New("house: camera picture: the fetch failed")
	// errPictureStale is what every reader of a fetch gets when the house was
	// changed while it ran: what it fetched is of the old house, so it is
	// given to nobody and kept by nobody. The handler asks once more.
	errPictureStale = errors.New("house: camera picture: the house changed while it was fetched")
)

// pictureOf is the camera's picture, from memory when it is under 10 seconds
// old and from the house still at the address it came from, else from Home
// Assistant. Callers have already been checked: what is kept is not tied to
// whoever fetched it. One fetch runs per camera at a time, and a caller that
// comes while it runs waits for its answer.
func (s *Service) pictureOf(ctx context.Context, h hub, key string) (p kept, err error) {
	s.mu.Lock()
	if have, ok := s.pictures[key]; ok {
		if s.deps.Clock.Now().Sub(have.at) < pictureFor && have.root == h.root {
			s.mu.Unlock()
			return have, nil
		}
		delete(s.pictures, key)
	}
	if f, ok := s.fetching[key]; ok && f.root == h.root {
		s.mu.Unlock()
		select {
		case <-f.done:
			return f.p, f.err
		case <-ctx.Done():
			return kept{}, fmt.Errorf("house: camera picture: %w", ctx.Err())
		}
	}
	f := &flight{done: make(chan struct{}), err: errFetchLost, root: h.root}
	s.fetching[key] = f
	began := s.generation
	s.mu.Unlock()

	// However the fetch ends, a panic included, it is no longer in flight and
	// those waiting for it are let go. A panic is logged as one fixed line
	// and fails as a 500 for the reader who made the fetch. A fetch that
	// began before the house was changed is of the old house: nobody is given
	// its picture, and it is not kept.
	defer func() {
		panicked := recover() != nil
		if panicked {
			kit.Log(ctx, s.deps.Log).ErrorContext(ctx, "house: a camera picture fetch failed unexpectedly")
			f.p, f.err = kept{}, errFetchLost
		}
		s.mu.Lock()
		if s.fetching[key] == f {
			delete(s.fetching, key)
		}
		switch {
		case f.err != nil:
		case s.generation != began:
			f.p, f.err = kept{}, errPictureStale
		default:
			s.pictures[key] = f.p
		}
		s.mu.Unlock()
		close(f.done)
		p, err = f.p, f.err
		if panicked {
			err = errFetchPanicked
		}
	}()
	f.p, f.err = s.fetch(ctx, h, key)
	return f.p, f.err
}

// fetchPicture asks Home Assistant for a camera's picture.
func (s *Service) fetchPicture(ctx context.Context, h hub, key string) (kept, error) {
	call := h.call(http.MethodGet, "/camera_proxy/"+url.PathEscape(key), nil)
	call.Header = http.Header{"Accept": {"image/jpeg, image/png"}}
	data, err := h.conn.Bytes(ctx, call)
	if err != nil {
		return kept{}, s.refusal(ctx, fmt.Errorf("house: camera picture: %w", refused(err)))
	}
	kind := http.DetectContentType(data)
	if len(data) == 0 || len(data) > pictureMost || (kind != "image/jpeg" && kind != "image/png") {
		return kept{}, kit.Refuse(noPicture)
	}
	return kept{at: s.deps.Clock.Now(), data: data, kind: kind, root: h.root}, nil
}

// forgetPictures drops the pictures of what is no longer a camera the house
// holds: held says, by key, whether a thing is one.
func (s *Service) forgetPictures(held map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.generation++
	// What is being fetched is of the house as it was: a reader who comes now
	// makes a fetch of its own and does not join it.
	clear(s.fetching)
	for key := range s.pictures {
		if !held[key] {
			delete(s.pictures, key)
		}
	}
}

// Stop drops every kept picture when House is switched off: nothing of the
// house stays in memory while the module is not running.
func (s *Service) Stop(context.Context) error {
	s.forgetPictures(nil)
	return nil
}

// IntegrationChanged drops every kept picture when a parent changes Home
// Assistant in any way: its address, its token, or taking the connection
// away. A fetch that was running does not keep its picture either. It is
// told the key and nothing more, and clears whatever the module's switch.
// Every copy of the server is told (kit.Changed carries it over the bus), so
// each drops its own pictures.
func (s *Service) IntegrationChanged(_ context.Context, key string) {
	if key == Key {
		s.forgetPictures(nil)
	}
}
