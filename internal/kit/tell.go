package kit

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

// Where what an operation tells sits in its metadata, and its names in the
// OpenAPI document.
const (
	tellsKey        = "tells"
	quietKey        = "quiet"
	eventExtension  = "x-event"
	topicsExtension = "x-topics"
)

// Telling is what a write says to everything else once it has succeeded.
type Telling struct {
	// Event names what happened, "thing.happened": what a webhook subscribes
	// to. It is "" when the handler publishes by itself.
	Event string
	// Topics are the areas whose screens should read again. A topic is a
	// query-key root on the frontend: a module's own is its id.
	Topics []string
}

// Tells says what a write tells the rest of the house. The platform
// publishes it once the handler has answered without an error, so every open
// screen holding one of the topics reads it again, and a refused write tells
// nobody. The handler publishes nothing itself:
//
//	kit.Op("water-plant", http.MethodPut, "/plants/{name}/watered", "Say a plant was watered", "Plants",
//		auth.CapWall, kit.Tells("example.watered", "example"))
//
// The frontend reads the topics from the same declaration: a change made
// with useChange refetches them on the screen that made it.
func Tells(event string, topics ...string) func(*huma.Operation) {
	return func(o *huma.Operation) { setTelling(o, Telling{Event: event, Topics: topics}) }
}

// Touches is Tells for a write whose handler publishes by itself, because
// what it says depends on what happened: kit.Raise tells of a notice raised
// or only updated. It names the areas, so the screen that made the change
// still reads them again; the platform publishes nothing for it.
func Touches(topics ...string) func(*huma.Operation) {
	return func(o *huma.Operation) { setTelling(o, Telling{Topics: topics}) }
}

// Quiet marks a write that tells nobody, and says why: signing in changes
// nothing another screen shows. Every write is Tells, Touches or Quiet; a
// test refuses one that has not said.
func Quiet(why string) func(*huma.Operation) {
	return func(o *huma.Operation) { o.Metadata[quietKey] = why }
}

func setTelling(o *huma.Operation, t Telling) {
	o.Metadata[tellsKey] = t
	if o.Extensions == nil {
		o.Extensions = map[string]any{}
	}
	if t.Event != "" {
		o.Extensions[eventExtension] = t.Event
	}
	o.Extensions[topicsExtension] = t.Topics
}

// ToldBy returns what an operation tells, and whether it tells anything.
func ToldBy(o *huma.Operation) (Telling, bool) {
	t, ok := o.Metadata[tellsKey].(Telling)
	return t, ok
}

// IsQuiet reports whether an operation was marked Quiet, with a reason.
func IsQuiet(o *huma.Operation) bool {
	why, _ := o.Metadata[quietKey].(string)
	return why != ""
}

type sayingKey struct{}

// Saying is what one request's handler has to add to the event its
// operation tells. The platform makes one per request.
type Saying struct {
	// Data is the webhook body. Nil keeps the event inside the house.
	Data any
}

// WithSaying returns a context whose handler can call Says, and where what
// it said is kept.
func WithSaying(ctx context.Context) (context.Context, *Saying) {
	s := &Saying{}
	return context.WithValue(ctx, sayingKey{}, s), s
}

// Says gives the event this request's operation tells a body, which is what
// offers it to webhooks. An event with no body never leaves the house, so a
// handler calls this only for news worth sending to a phone:
//
//	kit.Says(ctx, plantWatered{Name: in.Name})
//
// Outside an operation that Tells, it does nothing.
func Says(ctx context.Context, data any) {
	if s, ok := ctx.Value(sayingKey{}).(*Saying); ok {
		s.Data = data
	}
}
