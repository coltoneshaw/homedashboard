package house

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/houselink"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The link (docs/house-link.md): Home Assistant's integration dials the wall
// on GET /house/link and holds a websocket open. For now the link only
// proves itself, agrees a version and stays alive; what it says changes
// nothing in the house yet.

// wallSpeaks are the link versions this wall speaks (section 3).
var wallSpeaks = []int{houselink.Protocol}

// versionSentence is what the wall says when the two share no version.
var versionSentence = fmt.Sprintf("This wall speaks version %d of the link. Update the integration.", houselink.Protocol)

// linkTimes are the link's clocks. A test shortens them.
type linkTimes struct {
	// hello is how long the wall waits for hello after the upgrade.
	hello time.Duration
	// heartbeat is how often the wall pings, and pong how long it waits
	// for the answer.
	heartbeat, pong time.Duration
	// coolOff is how long a token is refused after a 4004 or 4005.
	coolOff time.Duration
	// write is how long one frame down may take.
	write time.Duration
}

var defaultLinkTimes = linkTimes{
	hello:     houselink.DeadlineSeconds * time.Second,
	heartbeat: houselink.HeartbeatSeconds * time.Second,
	pong:      houselink.DeadlineSeconds * time.Second,
	coolOff:   60 * time.Second,
	write:     houselink.DeadlineSeconds * time.Second,
}

// tokenRevokedEvent is what the platform tells when a token is revoked or
// the link token is made again.
const tokenRevokedEvent = "token.revoked"

// linkHolder is the one link and what is kept of it.
type linkHolder struct {
	mu     sync.Mutex
	status home.LinkStatus
	// coolOff is when each token may link again after a 4004 or 4005.
	coolOff map[int64]time.Time
}

// LinkStatus says whether Home Assistant is linked, since when, from where
// and with which versions.
func (s *Service) LinkStatus(context.Context) home.LinkStatus {
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	return s.link.status
}

// linkIsTheWayIn says whether Home Assistant comes in by the link rather
// than the REST hub: exactly when a live Home Assistant link token exists.
// It is the one place that answers it.
func (s *Service) linkIsTheWayIn(ctx context.Context) (bool, error) {
	_, err := s.deps.DB.HouseLinkTokenGet(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("house: is the link the way in: %w", err)
	}
	return true, nil
}

func (s *Service) registerLink(api huma.API) {
	huma.Register(api, kit.Op("open-house-link", http.MethodGet, "/house/link", "Link Home Assistant", "House", auth.CapHomeAssistant,
		kit.Socket(s.linkIsTheWayIn),
		kit.Describe("Upgraded to a websocket that Home Assistant's integration holds open (docs/house-link.md). "+
			"404 when House is off or no Home Assistant link token exists, before anything else is read. "+
			"400 for any query string, 403 for a Cookie or an Origin header, 401 for a missing or wrong bearer token, all before the upgrade. "+
			"429 for 60 seconds after the wall closed this token's link as too big or too fast.")),
		s.upgradeLink)
}

func (s *Service) upgradeLink(ctx context.Context, _ *struct{}) (*huma.StreamResponse, error) {
	p := auth.From(ctx)
	if s.coolingOff(p.TokenID) {
		return nil, kit.TryLater("Wait a minute before linking again.")
	}
	caller := kit.ClientIP(ctx)
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		c, err := kit.Upgrade(hctx)
		if err != nil {
			kit.Log(ctx, s.deps.Log).Info("Home Assistant link upgrade failed", "error", err)
			return
		}
		s.holdLink(ctx, c, p.TokenID, caller)
	}}, nil
}

// coolingOff says whether a token is still refused after a 4004 or 4005.
func (s *Service) coolingOff(token int64) bool {
	now := s.deps.Clock.Now()
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	until, ok := s.link.coolOff[token]
	if ok && !now.Before(until) {
		delete(s.link.coolOff, token)
		return false
	}
	return ok
}

// claim takes the one link for a caller, or says another holds it.
func (s *Service) claim(caller string) bool {
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	if s.link.status.Linked {
		return false
	}
	s.link.status = home.LinkStatus{
		Linked: true, Since: s.deps.Clock.Now(), Caller: caller,
		Refusal: s.link.status.Refusal, RefusedAt: s.link.status.RefusedAt,
	}
	return true
}

// release marks the link down, keeping the versions it named.
func (s *Service) release() {
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	s.link.status.Linked = false
	s.link.status.Since = s.deps.Clock.Now()
	s.link.status.Caller = ""
}

// named keeps the versions a hello named.
func (s *Service) named(h *houselink.Hello) {
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	s.link.status.Integration, s.link.status.HomeAssistant = h.Integration, h.HomeAssistant
}

// refused keeps the last refusal, and starts a token's cool-off after a
// 4004 or 4005.
func (s *Service) refused(token int64, code houselink.CloseCode, word string) {
	now := s.deps.Clock.Now()
	s.link.mu.Lock()
	defer s.link.mu.Unlock()
	s.link.status.Refusal, s.link.status.RefusedAt = word, now
	if code == houselink.CloseTooBig || code == houselink.CloseTooFast {
		s.link.coolOff[token] = now.Add(s.linkTimes.coolOff)
	}
}

// openLink is one websocket while it lasts.
type openLink struct {
	s     *Service
	c     *websocket.Conn
	token int64
	// lastHeard is when a frame last came up, for the heartbeat.
	lastHeard time.Time
	heardMu   sync.Mutex
	// ended is closed once, by whoever ends the link first.
	endOnce sync.Once
	ended   chan struct{}
	refused atomic.Bool
}

// holdLink runs the link until it ends.
func (s *Service) holdLink(ctx context.Context, c *websocket.Conn, token int64, caller string) {
	l := &openLink{s: s, c: c, token: token, ended: make(chan struct{})}
	defer func() { _ = c.CloseNow() }()
	log := kit.Log(ctx, s.deps.Log)
	if !s.claim(caller) {
		// Logged without the address: the open link is not touched.
		log.Warn("a second Home Assistant link was refused")
		l.refuse(ctx, houselink.CloseAlreadyLinked, "Another Home Assistant is already linked.")
		return
	}
	defer s.release()
	go l.watch(ctx)

	err := l.run(ctx)
	if refusal, ok := errors.AsType[*houselink.RefusalError](err); ok {
		if refusal.Close == houselink.CloseVersion {
			s.recordVersion(ctx)
		}
		l.refuse(ctx, refusal.Close, refusal.Reason)
		return
	}
	l.end()
	if !l.refused.Load() {
		log.Info("Home Assistant link dropped", "reason", dropReason(err))
	}
}

// run says hello and reads until the link ends or a message is refused.
func (l *openLink) run(ctx context.Context) error {
	late := time.AfterFunc(l.s.linkTimes.hello, func() {
		l.refuse(ctx, houselink.CloseNotProtocol, "Hello did not come in time.")
	})
	m, err := l.read(ctx, houselink.FrameBytes)
	late.Stop()
	if err != nil {
		return err
	}
	hello, ok := m.(*houselink.Hello)
	if !ok {
		return &houselink.RefusalError{Close: houselink.CloseNotProtocol, Reason: "The first message is hello."}
	}
	l.s.named(hello)
	version, ok := highestShared(hello.Protocols)
	if !ok {
		return &houselink.RefusalError{Close: houselink.CloseVersion, Reason: versionSentence}
	}
	if err := l.send(ctx, &houselink.Welcome{
		Protocol: version, Wall: l.s.wallVersion(), Limits: houselink.CurrentLimits(),
		DeadlineSeconds: houselink.DeadlineSeconds, HeartbeatSeconds: houselink.HeartbeatSeconds,
	}); err != nil {
		return err
	}
	go l.heartbeat(ctx)

	// The first frame after welcome must be the snapshot, read at its own
	// limit; every frame after at the default (section 12).
	limit := int64(houselink.SnapshotBytes)
	for first := true; ; first = false {
		m, err := l.read(ctx, limit)
		if err != nil {
			return err
		}
		limit = houselink.FrameBytes
		switch m.(type) {
		case *houselink.Hello:
			return &houselink.RefusalError{Close: houselink.CloseNotProtocol, Reason: "Hello comes once."}
		case *houselink.Snapshot:
		default:
			if first {
				return &houselink.RefusalError{Close: houselink.CloseNotProtocol, Reason: "The first message after welcome is the snapshot."}
			}
		}
		// What the link says changes nothing in the house yet.
	}
}

// read takes one frame up at a limit and decodes it. A frame over the limit
// is never held whole: the library stops at the limit, and so does the copy.
func (l *openLink) read(ctx context.Context, limit int64) (houselink.Message, error) {
	l.c.SetReadLimit(limit + 1)
	kind, r, err := l.c.Reader(ctx)
	if err != nil {
		return nil, fmt.Errorf("house: link read: %w", err)
	}
	l.heard()
	if kind != websocket.MessageText {
		return nil, &houselink.RefusalError{Close: houselink.CloseNotProtocol, Reason: "Binary frames are not the protocol."}
	}
	frame, err := io.ReadAll(io.LimitReader(r, limit+1))
	if errors.Is(err, websocket.ErrMessageTooBig) || int64(len(frame)) > limit {
		return nil, &houselink.RefusalError{Close: houselink.CloseTooBig, Reason: "A frame was over the limit."}
	}
	if err != nil {
		return nil, fmt.Errorf("house: link read: %w", err)
	}
	m, err := houselink.Decode(frame, houselink.Up)
	if err != nil {
		return nil, fmt.Errorf("house: link message: %w", err)
	}
	return m, nil
}

// send writes one message down.
func (l *openLink) send(ctx context.Context, m houselink.Message) error {
	frame, err := houselink.Encode(m)
	if err != nil {
		return fmt.Errorf("house: link send: %w", err)
	}
	wctx, cancel := context.WithTimeout(ctx, l.s.linkTimes.write)
	defer cancel()
	if err := l.c.Write(wctx, websocket.MessageText, frame); err != nil {
		return fmt.Errorf("house: link send: %w", err)
	}
	return nil
}

// heard marks the other side alive.
func (l *openLink) heard() {
	l.heardMu.Lock()
	defer l.heardMu.Unlock()
	l.lastHeard = time.Now()
}

// heardWithin says whether a frame came up in the last d.
func (l *openLink) heardWithin(d time.Duration) bool {
	l.heardMu.Lock()
	defer l.heardMu.Unlock()
	return time.Since(l.lastHeard) < d
}

// heartbeat pings every heartbeat and drops the link when a pong is missed
// and nothing else came up meanwhile (section 8).
func (l *openLink) heartbeat(ctx context.Context) {
	tick := time.NewTicker(l.s.linkTimes.heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-l.ended:
			return
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		pctx, cancel := context.WithTimeout(ctx, l.s.linkTimes.pong)
		err := l.c.Ping(pctx)
		cancel()
		if err != nil && !l.heardWithin(l.s.linkTimes.pong) {
			l.end()
			_ = l.c.CloseNow()
			return
		}
	}
}

// refuse sends the error for a 4xxx close and closes with it, once.
func (l *openLink) refuse(ctx context.Context, code houselink.CloseCode, reason string) {
	l.endOnce.Do(func() {
		close(l.ended)
		l.refused.Store(true)
		word, _ := houselink.ErrorCodeFor(code)
		l.s.refused(l.token, code, word)
		_ = l.send(ctx, &houselink.Error{Code: word, Message: reason})
		_ = l.c.Close(websocket.StatusCode(code), word)
	})
}

// watch closes the link when its token is revoked (4001) or House is
// switched off (1000), as the bus tells it.
func (l *openLink) watch(ctx context.Context) {
	if l.s.deps.Bus == nil {
		return
	}
	heard, cancel := l.s.deps.Bus.Subscribe()
	defer cancel()
	for {
		select {
		case <-l.ended:
			return
		case <-ctx.Done():
			return
		case e, ok := <-heard:
			if !ok {
				return
			}
			l.weigh(ctx, e)
		}
	}
}

// weigh closes the link if an event ended what it stands on. The event
// carries no token, so the link asks whether its own is still live. Not
// knowing, it closes: Home Assistant is asked for its token again.
func (l *openLink) weigh(ctx context.Context, e events.Event) {
	switch {
	case e.Type == tokenRevokedEvent:
		_, err := l.s.deps.DB.APITokenByID(ctx, l.token)
		if err == nil {
			return
		}
		if !errors.Is(err, store.ErrNotFound) {
			kit.Log(ctx, l.s.deps.Log).Warn("could not tell whether the link's token is live", "error", err)
		}
		l.refuse(ctx, houselink.CloseRevoked, "The token was revoked.")
	case slices.Contains(e.Topics, "modules") && l.s.deps.Src != nil && l.s.deps.Src.ModuleOn != nil:
		on, err := l.s.deps.Src.ModuleOn(ctx, "house")
		if err != nil || on {
			return
		}
		l.endOnce.Do(func() {
			close(l.ended)
			l.refused.Store(true)
			_ = l.c.Close(websocket.StatusNormalClosure, "")
		})
	}
}

// end marks the link ended without a refusal of the wall's.
func (l *openLink) end() {
	l.endOnce.Do(func() { close(l.ended) })
}

// highestShared is the highest version both speak.
func highestShared(theirs []int) (int, bool) {
	best := 0
	for _, v := range theirs {
		if v > best && slices.Contains(wallSpeaks, v) {
			best = v
		}
	}
	return best, best > 0
}

// wallVersion is this server's version for welcome, never empty.
func (s *Service) wallVersion() string {
	if s.deps.Version == "" {
		return "dev"
	}
	return s.deps.Version
}

// recordVersion writes the one Admin line for a link refused for its
// version. The caller's address is kept out: it is held in memory only.
func (s *Service) recordVersion(ctx context.Context) {
	st := s.LinkStatus(ctx)
	err := kit.Record(kit.WithClientIP(ctx, ""), s.deps, kit.Entry{
		Module: ID, Kind: "link", Title: "Home Assistant link refused",
		Detail:  versionSentence,
		Code:    kit.CodeInvalid,
		Err:     errors.New("house: no shared link version"),
		Refused: true,
		Facts:   []kit.Fact{{Label: "Integration", Value: st.Integration}, {Label: "Home Assistant", Value: st.HomeAssistant}},
	})
	if err != nil {
		kit.Log(ctx, s.deps.Log).Error("could not record the link's version refusal", "error", err)
	}
}

// dropReason says in a word why a link ended, for the log.
func dropReason(err error) string {
	switch websocket.CloseStatus(err) {
	case -1:
		if errors.Is(err, context.Canceled) {
			return "stopped"
		}
		return "connection lost"
	default:
		return "closed by Home Assistant"
	}
}
