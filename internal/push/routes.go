package push

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a person is told. None of them says anything about an address, or
// whose another phone is.
const (
	notSetUp      = "Notices on phones are not set up."
	notHere       = "Sign in on this phone with your face or PIN first."
	notAWall      = "A wall screen cannot get a person's notices."
	notYourself   = "Sign in as yourself on this phone first."
	someoneElses  = "This phone is set up for someone else."
	otherDevice   = "This browser already gets notices as another device. Remove that one in Admin first."
	badAddress    = "This browser's push service is not one the house can use."
	badKeys       = "This browser's keys are not valid."
	tooOften      = "This phone was set up too often. Try again later."
	nothingToStop = "Notices are not on here."
)

// Routes registers who gets notices on which phone.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-push", http.MethodGet, "/push", "Whether this phone gets notices", "Push", auth.CapWall,
		kit.Describe("`publicKey` is what the browser subscribes with, and is not a secret. `enabled` is false, with no key, when the server is not set up to send.")), s.get)
	huma.Register(api, kit.Op("subscribe-push", http.MethodPut, "/push/subscription", "Get notices on this phone", "Push", auth.CapWall,
		kit.Describe("For the person signed in on this device by their face or PIN, and only for themselves; again replaces what was there. "+
			"A parent's takes their PIN on the request every time. "+
			"403 for a screen with nobody signed in, a proxy sign-in, a service token, a wall, and a write a parent's PIN covers on someone else's session. "+
			"409 when notices are not set up, when the phone is set up for someone else, and when another device has the same address. "+
			"422 for an address that is not a known push service's, or has a query. 429 after five in an hour. The address is kept sealed and never sent back."),
		kit.Tells("push.updated", Topic)), s.subscribe)
	huma.Register(api, kit.Op("unsubscribe-push", http.MethodDelete, "/push/subscription", "Stop notices on this phone", "Push", auth.CapWall,
		kit.Describe("By the person they are for, or a parent. 404 when there are none."),
		kit.Tells("push.updated", Topic)), s.unsubscribe)
	huma.Register(api, kit.Op("read-push-delivery", http.MethodPost, "/push/deliveries", "The line for a push that arrived", "Push", auth.CapWall,
		kit.Describe("Answers the device the push was sent to with one fixed sentence, for an hour and as often as it asks. "+
			"What its person may be told is worked out again: a notice that is gone, or that they may no longer see, is a neutral line. "+
			"404 for any other device and for a token that is not known or too old. It changes nothing."),
		kit.Reads("reads a delivery")), s.delivery)
	huma.Register(api, kit.Op("list-push-subscriptions", http.MethodGet, "/push/subscriptions", "The phones that get notices", "Push", auth.CapParent,
		kit.Describe("Never a phone's address. `missing` says what the server needs before phones can get notices.")), s.list)
	huma.Register(api, kit.Op("remove-push-subscription", http.MethodDelete, "/push/subscriptions/{id}", "Stop notices on a phone", "Push", auth.CapParent,
		kit.Tells("push.updated", Topic)), s.remove)
}

type pushOutput struct {
	Body wire.Push
}

func (s *Service) get(ctx context.Context, _ *struct{}) (*pushOutput, error) {
	out, err := s.answer(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

func (s *Service) answer(ctx context.Context) (*pushOutput, error) {
	u := s.setup()
	out := &pushOutput{Body: wire.Push{Enabled: u.enabled()}}
	if u.enabled() {
		out.Body.PublicKey = u.key.Public()
	}
	device := auth.IdentityFrom(ctx).Device
	if device == nil {
		return out, nil
	}
	sub, err := s.deps.DB.PushSubscriptionOfDevice(ctx, device.ID)
	if errors.Is(err, store.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	person, signedIn := kit.Actor(ctx)
	out.Body.ThisPhone.Subscribed = !signedIn || person == sub.PersonID
	return out, nil
}

type subscribeInput struct {
	Body wire.PushSubscribe
}

func (s *Service) subscribe(ctx context.Context, in *subscribeInput) (*pushOutput, error) {
	if err := s.save(ctx, &in.Body); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.get(ctx, nil)
}

// themselves is the device and the person of a write that turns notices on:
// the person signed in on it, and nobody a PIN on the request made of it.
func themselves(ctx context.Context) (*store.Device, int64, error) {
	id := auth.IdentityFrom(ctx)
	person, ok := kit.Actor(ctx)
	if !ok || id.Principal.Kind != auth.KindPIN || id.Device == nil {
		return nil, 0, kit.Forbidden(notHere)
	}
	if id.Device.Kind != "browser" {
		return nil, 0, kit.Forbidden(notAWall)
	}
	// A parent's PIN typed over a kid's session, or over another parent's,
	// makes the write the parent's and leaves the phone whose it is.
	if id.SignedInAt() != person {
		return nil, 0, kit.Forbidden(notYourself)
	}
	return id.Device, person, nil
}

func (s *Service) save(ctx context.Context, in *wire.PushSubscribe) error {
	device, person, err := themselves(ctx)
	if err != nil {
		return err
	}
	u := s.setup()
	if !u.enabled() {
		return kit.Refuse(notSetUp)
	}
	// Whoever holds a parent's unlocked phone is not the parent.
	if auth.From(ctx).Role == auth.RoleParent {
		if err := kit.RequirePIN(ctx, kit.EveryTime); err != nil {
			return err
		}
	}
	if wait, ok := s.writes.take(device.ID); !ok {
		return kit.TryLaterAfter(tooOften, wait)
	}
	to, err := webpush.ParseEndpoint(in.Endpoint)
	if err != nil {
		return kit.Invalid(badAddress)
	}
	if _, err := webpush.ParsePhoneKeys(in.Keys.P256dh, in.Keys.Auth); err != nil {
		return kit.Invalid(badKeys)
	}
	row, err := s.seal(device.ID, person, &to, sealedKeys{P256dh: in.Keys.P256dh, Auth: in.Keys.Auth}, u.key.ID())
	if err != nil {
		return err
	}
	switch err := s.deps.DB.PushSubscribe(ctx, row); {
	case errors.Is(err, store.ErrPushOtherPerson):
		return kit.Refuse(someoneElses)
	case errors.Is(err, store.ErrPushOtherDevice):
		return kit.Refuse(otherDevice)
	case err != nil:
		return err
	}
	kit.Logs(ctx, kit.LogLine{PersonID: person, Kind: logKind, Title: "Notices turned on on " + device.Name, Private: true})
	return nil
}

func (s *Service) unsubscribe(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := s.stop(ctx); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) stop(ctx context.Context) error {
	id := auth.IdentityFrom(ctx)
	if _, ok := kit.Actor(ctx); !ok || id.Principal.Kind != auth.KindPIN || id.Device == nil {
		return kit.Forbidden(notHere)
	}
	sub, err := s.deps.DB.PushSubscriptionOfDevice(ctx, id.Device.ID)
	if errors.Is(err, store.ErrNotFound) {
		return kit.Missing(nothingToStop)
	}
	if err != nil {
		return err
	}
	if err := kit.ActFor(ctx, sub.PersonID); err != nil {
		return err
	}
	return s.removeOne(ctx, sub.ID)
}

func (s *Service) remove(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	if err := s.removeOne(ctx, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) removeOne(ctx context.Context, id int64) error {
	gone, err := s.deps.DB.PushUnsubscribe(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return kit.Missing(nothingToStop)
	}
	if err != nil {
		return err
	}
	logOff(ctx, gone.PersonID, gone.DeviceName)
	return nil
}

type phonesOutput struct {
	Body wire.PushPhones
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*phonesOutput, error) {
	subs, err := s.deps.DB.PushSubscriptions(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	types, err := s.types(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	u := s.setup()
	out := &phonesOutput{Body: wire.PushPhones{
		Enabled: u.enabled(), Missing: append([]string{}, u.missing...), Phones: make([]wire.PushPhone, 0, len(subs)), Types: types,
	}}
	for i := range subs {
		p := &subs[i]
		out.Body.Phones = append(out.Body.Phones, wire.PushPhone{
			ID: p.ID, PersonID: p.PersonID, Person: p.PersonName, DeviceID: p.DeviceID, Device: p.DeviceName, Service: p.Service,
			NeedsTurningOnAgain: u.hasKey && p.VapidID != u.key.ID(),
			CreatedAt:           p.CreatedAt, UpdatedAt: p.UpdatedAt, LastSentAt: p.LastSentAt,
		})
	}
	return out, nil
}

// types are the notice types that can go to phones, of the modules that are
// on, each with its switch.
func (s *Service) types(ctx context.Context) ([]wire.PushType, error) {
	lines, err := home.PushTypes(ctx, s.deps)
	if err != nil {
		return nil, err
	}
	out := make([]wire.PushType, 0, len(lines))
	for _, l := range lines {
		out = append(out, wire.PushType{Type: l.Type, Module: l.Module, Line: l.Line, Phone: l.On})
	}
	return out, nil
}
