package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

const (
	sendEvery = 10 * time.Second
	// newFor is how old a notice may be and still start a push.
	newFor = 10 * time.Minute
	// tokenLife is how long a token can be exchanged for its line, and the
	// longest a push service is asked to hold a push.
	tokenLife = time.Hour
	// The most sends in one run, and how long a run starts new ones for. What
	// is left waits for the next run.
	mostPerRun = 20
	runFor     = 45 * time.Second
	// The most a phone is sent. The rest is dropped.
	mostPerHour = 6
	mostPerDay  = 30
	// answerMost is the most read of a push service's answer, in bytes.
	answerMost = 1024
	// digestTopic is the purpose of the digest a push's topic is cut from.
	digestTopic = "push:topic"
	topicSize   = 32
	urgent      = "urgent"
)

// waits are how long after each failed try the next one is.
var waits = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}

// tally is what one run did, for its log entry. It holds nothing about a
// notice, a person or an address.
type tally struct {
	sent, removed, dropped, failed int
	services                       map[string]int
}

// send tells the phones about new notices, and sends again what did not
// arrive. A server that is not set up to send does nothing.
func (s *Service) send(ctx context.Context) error {
	u := s.setup()
	if !u.enabled() {
		return nil
	}
	lines, err := home.LivePushLines(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("push: lines: %w", err)
	}
	if err := s.fanOut(ctx, u.key.ID(), lines); err != nil {
		return err
	}
	started := s.deps.Clock.Now()
	ctx, trace := kit.Traced(ctx)
	done := tally{services: map[string]int{}}
	sendErr := s.sendDue(ctx, &u.key, lines, &done)
	if done.sent > 0 || done.removed > 0 {
		facts := []kit.Fact{kit.Count("dropped", done.dropped), kit.Count("failed", done.failed)}
		for _, service := range []string{"apple", "google", "mozilla"} {
			if n := done.services[service]; n > 0 {
				facts = append(facts, kit.Count(service, n))
			}
		}
		err := kit.Record(ctx, s.deps, kit.Entry{
			Module: webpush.IntegrationKey, Kind: "send", Started: started, Calls: trace, Source: kit.SourceService,
			Title: fmt.Sprintf("Sent %d, removed %d", done.sent, done.removed), Facts: facts,
		})
		if err != nil {
			return errors.Join(sendErr, fmt.Errorf("push: record send: %w", err))
		}
	}
	return sendErr
}

// reader is the person a phone belongs to as a reader of notices, with the
// role they have now. The run and the phone's own question both ask it.
func (s *Service) reader(ctx context.Context, personID int64, role string) (store.NoticeReader, error) {
	return home.NoticeReaderFor(ctx, s.deps, auth.Principal{Kind: auth.KindPIN, PersonID: personID, Role: role})
}

// fanOut writes a delivery for each new notice and each phone whose person
// GET /notices would send it to, when its type goes to phones.
func (s *Service) fanOut(ctx context.Context, vapidID string, lines map[string]string) error {
	reading, err := s.deps.DB.PushReadingNow(ctx)
	if err != nil {
		return fmt.Errorf("push: fan out: %w", err)
	}
	people, err := s.deps.DB.PushPeople(ctx, vapidID)
	if err != nil {
		return fmt.Errorf("push: fan out: %w", err)
	}
	oldest := s.deps.Clock.Now().Add(-newFor)
	var pairs []store.PushPair
	for _, p := range people {
		reader, err := s.reader(ctx, p.PersonID, p.Role)
		if err != nil {
			return fmt.Errorf("push: fan out: %w", err)
		}
		notices, err := s.deps.DB.NoticeList(ctx, reader)
		if err != nil {
			return fmt.Errorf("push: fan out: %w", err)
		}
		for i := range notices {
			n := &notices[i]
			if _, goes := lines[n.Type]; goes && n.ID > reading.From && n.CreatedAt.After(oldest) {
				pairs = append(pairs, store.PushPair{SubscriptionID: p.SubscriptionID, NoticeID: n.ID})
			}
		}
	}
	if _, err := s.deps.DB.PushFanOut(ctx, reading.To, pairs); err != nil {
		return fmt.Errorf("push: fan out: %w", err)
	}
	return nil
}

func (s *Service) sendDue(ctx context.Context, key *webpush.Key, lines map[string]string, done *tally) error {
	stop := s.deps.Clock.Now().Add(runFor)
	var conn *outside.Conn
	for tries := 0; tries < mostPerRun && s.deps.Clock.Now().Before(stop); {
		d, err := s.deps.DB.PushClaim(ctx, key.ID())
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("push: send: %w", err)
		}
		n, err := s.stillGoes(ctx, d, lines)
		if err != nil {
			return fmt.Errorf("push: send: %w", err)
		}
		if n == nil {
			done.dropped++
			if err := s.deps.DB.PushDropped(ctx, d.ID); err != nil {
				return fmt.Errorf("push: send: %w", err)
			}
			continue
		}
		if conn == nil {
			if conn, err = kit.Connect(ctx, s.deps, webpush.IntegrationKey); err != nil {
				return fmt.Errorf("push: connect: %w", err)
			}
		}
		tries++
		if err := s.sendOne(ctx, conn, key, d, n, done); err != nil {
			return err
		}
	}
	return nil
}

// stillGoes is the notice of a delivery, read again for its person now, or
// nil when it is not to be sent: the phone, the notice or the type's line is
// gone, it is quiet hours, or the phone has had its share.
func (s *Service) stillGoes(ctx context.Context, d *store.PushDelivery, lines map[string]string) (*store.Notice, error) {
	now := s.deps.Clock.Now()
	if !d.Live || d.Attempts > len(waits) || now.Sub(d.CreatedAt) >= tokenLife {
		return nil, nil
	}
	n, err := s.notice(ctx, d.NoticeID, d.PersonID, d.Role, lines)
	if n == nil || err != nil {
		return nil, err
	}
	if n.Level != urgent {
		set, err := s.deps.DB.SettingsGet(ctx)
		if err != nil {
			return nil, err
		}
		local, err := home.LocalNow(ctx, s.deps)
		if err != nil {
			return nil, err
		}
		if set.PhoneQuiet.Holds(dates.TimeOfDay{Hour: local.Now.Hour(), Minute: local.Now.Minute()}) {
			return nil, nil
		}
	}
	hour, day, err := s.deps.DB.PushSentCounts(ctx, d.SubscriptionID)
	if err != nil || hour >= mostPerHour || day >= mostPerDay {
		return nil, err
	}
	return n, nil
}

// notice is a notice that is up for a person now and whose type goes to
// phones, or nil.
func (s *Service) notice(ctx context.Context, id, personID int64, role string, lines map[string]string) (*store.Notice, error) {
	reader, err := s.reader(ctx, personID, role)
	if err != nil {
		return nil, err
	}
	notices, err := s.deps.DB.NoticeList(ctx, reader)
	if err != nil {
		return nil, err
	}
	for i := range notices {
		if _, goes := lines[notices[i].Type]; goes && notices[i].ID == id {
			return &notices[i], nil
		}
	}
	return nil, nil
}

func (s *Service) sendOne(
	ctx context.Context, conn *outside.Conn, key *webpush.Key, d *store.PushDelivery, n *store.Notice, done *tally,
) error {
	call, hash, err := s.pushOf(conn, key, d, n)
	if err != nil {
		// What is kept cannot be read or is not an address the house sends
		// to. The error may name neither, so only the count says so; the
		// sweep removes one that no longer opens.
		done.failed++
		if err := s.deps.DB.PushFailed(ctx, d.ID); err != nil {
			return fmt.Errorf("push: send: %w", err)
		}
		return nil
	}
	err = s.deps.DB.PushLeaving(ctx, d.ID, hash)
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("push: send: %w", err)
	}
	_, err = conn.Bytes(ctx, *call)
	if ctx.Err() != nil {
		// The server is stopping. The claim runs out and the next one sends
		// it: the topic makes a second copy replace the first.
		return fmt.Errorf("push: send: %w", ctx.Err())
	}
	if err := s.outcome(ctx, d, err, done); err != nil {
		return fmt.Errorf("push: send: %w", err)
	}
	return nil
}

// outcome keeps what the push service answered.
func (s *Service) outcome(ctx context.Context, d *store.PushDelivery, answer error, done *tally) error {
	status := outside.StatusOf(answer)
	switch {
	case answer == nil:
		done.sent++
		done.services[d.Service]++
		return s.deps.DB.PushSent(ctx, d)
	case status == http.StatusNotFound || status == http.StatusGone:
		done.failed++
		removed, err := s.deps.DB.PushGone(ctx, d)
		done.removed += removed
		return err
	case errors.Is(answer, outside.ErrRefused) || status == http.StatusBadRequest:
		done.failed++
		removed, err := s.deps.DB.PushRefused(ctx, d)
		done.removed += removed
		return err
	case (status == 0 || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError) && d.Attempts < len(waits):
		return s.deps.DB.PushAgain(ctx, d.ID, waits[d.Attempts])
	default:
		done.failed++
		return s.deps.DB.PushFailed(ctx, d.ID)
	}
}

// pushOf is the call that carries a new token to a phone, and the hash the
// token is known by. The address and the keys are opened here and go nowhere
// but into the call.
func (s *Service) pushOf(conn *outside.Conn, key *webpush.Key, d *store.PushDelivery, n *store.Notice) (*outside.Call, string, error) {
	address, err := s.deps.Outside.Open(whose("endpoint", d.Phone.DeviceID), d.Phone.EndpointSealed)
	if err != nil {
		return nil, "", fmt.Errorf("push: open address: %w", err)
	}
	to, err := webpush.ParseEndpoint(address.Reveal())
	if err != nil {
		return nil, "", fmt.Errorf("push: address: %w", err)
	}
	opened, err := s.deps.Outside.Open(whose("keys", d.Phone.DeviceID), d.Phone.KeysSealed)
	if err != nil {
		return nil, "", fmt.Errorf("push: open keys: %w", err)
	}
	var kept sealedKeys
	if err := json.Unmarshal([]byte(opened.Reveal()), &kept); err != nil {
		return nil, "", errors.New("push: the kept keys do not read")
	}
	phone, err := webpush.ParsePhoneKeys(kept.P256dh, kept.Auth)
	if err != nil {
		return nil, "", fmt.Errorf("push: keys: %w", err)
	}
	token, err := webpush.NewToken()
	if err != nil {
		return nil, "", fmt.Errorf("push: token: %w", err)
	}
	payload, err := webpush.Payload(token)
	if err != nil {
		return nil, "", fmt.Errorf("push: payload: %w", err)
	}
	body, err := webpush.Encrypt(phone, payload)
	if err != nil {
		return nil, "", fmt.Errorf("push: encrypt: %w", err)
	}
	now := s.deps.Clock.Now()
	subject := conn.Setting("subject")
	if subject == "" {
		subject = s.deps.PublicURL
	}
	authorization, err := key.Authorization(to, subject, now)
	if err != nil {
		return nil, "", fmt.Errorf("push: authorization: %w", err)
	}
	topic, err := s.deps.Outside.Digest(digestTopic, strconv.FormatInt(n.ID, 10))
	if err != nil {
		return nil, "", fmt.Errorf("push: topic: %w", err)
	}
	urgency := "normal"
	if n.Level == urgent {
		urgency = "high"
	}
	life := tokenLife
	if n.ExpiresAt != nil {
		life = min(life, n.ExpiresAt.Sub(now))
	}
	header := http.Header{}
	header.Set("Authorization", authorization)
	header.Set("Content-Encoding", "aes128gcm")
	header.Set("TTL", strconv.Itoa(int(life.Seconds())))
	header.Set("Urgency", urgency)
	header.Set("Topic", topic[:topicSize])
	return &outside.Call{
		Method: http.MethodPost, URL: to.URL(), Raw: body, ContentType: "application/octet-stream", Header: header,
		NoRedirect: true, HidePath: true, NoNote: true, Most: answerMost,
	}, auth.HashToken(token), nil
}
